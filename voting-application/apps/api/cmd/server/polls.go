package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type api struct {
	db      database
	publish func(context.Context, int64) error
}

func routes(db database, publish func(context.Context, int64) error) http.Handler {
	a := api{db, publish}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/polls", a.list)
	mux.HandleFunc("POST /api/v1/polls", a.create)
	mux.HandleFunc("POST /api/v1/polls/{poll_id}", a.vote)
	mux.HandleFunc("GET /api/v1/polls/{poll_id}", a.results)
	return mux
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]any{"status": status, "error": message})
}

func dbError(w http.ResponseWriter, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "poll not found")
		return
	}
	log.Print(err)
	fail(w, 500, "database error")
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	return d.Decode(dst) == nil && d.Decode(new(any)) == io.EOF
}

func pollID(w http.ResponseWriter, r *http.Request) int64 {
	id, err := strconv.ParseInt(r.PathValue("poll_id"), 10, 64)
	if err != nil || id < 1 {
		fail(w, 400, "invalid poll ID")
		return 0
	}
	return id
}

func (a api) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Question string            `json:"question"`
		Options  map[string]string `json:"option"`
	}
	if !decode(w, r, &input) || strings.TrimSpace(input.Question) == "" || len(input.Options) < 2 {
		fail(w, 400, "provide a question and at least two options")
		return
	}
	for key, label := range input.Options {
		if strings.TrimSpace(key) == "" || len(key) > 128 || strings.TrimSpace(label) == "" {
			fail(w, 400, "provide nonempty labels and keys up to 128 bytes")
			return
		}
	}
	// Insert the poll and all its options atomically.
	var id int64
	err := a.db.QueryRow(r.Context(), `WITH poll AS (
 INSERT INTO polls(question) VALUES ($1) RETURNING id
), choices AS (
 INSERT INTO poll_options(poll_id, option_key, option)
 SELECT poll.id, key, value FROM poll, jsonb_each_text($2::jsonb)
)
SELECT id FROM poll`, input.Question, input.Options).Scan(&id)
	if err != nil {
		dbError(w, err)
		return
	}
	respond(w, 201, map[string]any{"status": 201, "poll_id": id})
}

func (a api) vote(w http.ResponseWriter, r *http.Request) {
	id := pollID(w, r)
	if id == 0 {
		return
	}
	var input struct {
		Option string `json:"option"`
	}
	if !decode(w, r, &input) || strings.TrimSpace(input.Option) == "" {
		fail(w, 400, "provide an option key")
		return
	}
	var optionID *int64
	err := a.db.QueryRow(r.Context(), `SELECT o.id FROM polls p
LEFT JOIN poll_options o ON o.poll_id=p.id AND o.option_key=$2
WHERE p.id=$1`, id, input.Option).Scan(&optionID)
	if err != nil {
		dbError(w, err)
		return
	}
	if optionID == nil {
		fail(w, 400, "unknown poll option")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := a.publish(ctx, *optionID); err != nil {
		log.Print(err)
		fail(w, 503, "vote delivery unconfirmed")
		return
	}
	respond(w, 202, map[string]int{"status": 202})
}

func (a api) results(w http.ResponseWriter, r *http.Request) {
	id := pollID(w, r)
	if id == 0 {
		return
	}
	var question string
	var options map[string]string
	var votes map[string]int64
	err := a.db.QueryRow(r.Context(), `SELECT p.question,
 jsonb_object_agg(c.option_key,c.option), jsonb_object_agg(c.option_key,c.total)
 FROM polls p JOIN (
 SELECT o.poll_id,o.option_key,o.option,count(v.option_id) AS total
 FROM poll_options o LEFT JOIN votes v ON v.option_id=o.id
 WHERE o.poll_id=$1 GROUP BY o.id
 ) c ON c.poll_id=p.id WHERE p.id=$1 GROUP BY p.id`, id).Scan(&question, &options, &votes)
	if err != nil {
		dbError(w, err)
		return
	}
	respond(w, 200, map[string]any{"poll_id": id, "question": question, "option": options, "votes": votes})
}

func (a api) list(w http.ResponseWriter, r *http.Request) {
	var polls json.RawMessage
	err := a.db.QueryRow(r.Context(), `
 SELECT COALESCE(json_agg(json_build_object(
   'poll_id', id, 'question', question
 ) ORDER BY id DESC), '[]'::json) FROM polls`).Scan(&polls)
	if err != nil {
		dbError(w, err)
		return
	}
	respond(w, http.StatusOK, polls)
}

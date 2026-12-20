package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

type optionLookup struct {
	id  *int64
	err error
}

func (o optionLookup) QueryRow(context.Context, string, ...any) pgx.Row { return o }
func (o optionLookup) Scan(dest ...any) error {
	*dest[0].(**int64) = o.id
	return o.err
}

func TestVote(t *testing.T) {
	id := int64(42)
	valid := optionLookup{id: &id}
	for _, tc := range []struct {
		name, body string
		lookup     optionLookup
		status     int
	}{
		{"accepted", `{"option":"a"}`, valid, 202},
		{"unknown option", `{"option":"b"}`, optionLookup{}, 400},
		{"missing poll", `{"option":"a"}`, optionLookup{err: pgx.ErrNoRows}, 404},
		{"blank", `{"option":" "}`, valid, 400},
		{"trailing JSON", `{"option":"a"} {}`, valid, 400},
		{"unconfirmed", `{"option":"a"}`, valid, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			handler := routes(tc.lookup, func(_ context.Context, got int64) error {
				calls++
				if got != id {
					t.Fatalf("published option %d", got)
				}
				if tc.status == 503 {
					return errors.New("broker unavailable")
				}
				return nil
			})
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/polls/1", strings.NewReader(tc.body)))
			if w.Code != tc.status {
				t.Errorf("got %d, want %d", w.Code, tc.status)
			}
			want := 0
			if tc.status == 202 || tc.status == 503 {
				want = 1
			}
			if calls != want {
				t.Errorf("published %d times, want %d", calls, want)
			}
		})
	}
}

func TestRejectInvalidPoll(t *testing.T) {
	for _, body := range []string{`{"question":"","option":{"a":"A","b":"B"}}`, `{"question":"Pick","option":{"a":"A"}}`, `{"question":"Pick","option":{"a":"A","b":" "}}`} {
		w := httptest.NewRecorder()
		routes(nil, nil).ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/polls", strings.NewReader(body)))
		if w.Code != 400 {
			t.Errorf("got %d for %s", w.Code, body)
		}
	}
}

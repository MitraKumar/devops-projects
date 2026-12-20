package main

import (
	"context"
	"encoding/hex"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/MitraKumar/devopsproject/voting-application/worker/internal/queue"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://user:password@localhost:5432/votes?sslmode=disable"
	}
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	broker, err := queue.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer broker.Close()
	ch, err := broker.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()
	if err := ch.Qos(16, 0, false); err != nil {
		log.Fatal(err)
	}
	messages, err := ch.Consume(broker.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}
	for msg := range messages {
		id, err := strconv.ParseInt(string(msg.Body), 10, 64)
		event, decodeErr := hex.DecodeString(msg.MessageId)
		if err != nil || id <= 0 || decodeErr != nil || len(event) != 16 {
			log.Print("discarding malformed vote")
			if err := msg.Reject(false); err != nil {
				log.Fatal(err)
			}
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		// A delivery retried after a lost acknowledgement must count only once.
		_, err = db.Exec(ctx, `INSERT INTO votes(event_id,option_id)
SELECT $1::text::uuid,id FROM poll_options WHERE id=$2
ON CONFLICT (event_id) DO NOTHING`, msg.MessageId, id)
		cancel()
		if err != nil {
			log.Print(err)
			time.Sleep(time.Second)
			if err := msg.Nack(false, true); err != nil {
				log.Fatal(err)
			}
			continue
		}
		if err := msg.Ack(false); err != nil {
			log.Fatal(err)
		}
	}
	log.Fatal("vote consumer disconnected")
}

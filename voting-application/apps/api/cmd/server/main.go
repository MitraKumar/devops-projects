package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/MitraKumar/devopsproject/voting-application/internal/queue"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type database interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://user:password@localhost:5432/votes?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	broker, err := queue.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer broker.Close()
	server := &http.Server{Addr: ":8080", Handler: routes(db, broker.Publish), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

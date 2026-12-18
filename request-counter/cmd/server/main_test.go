package main

import (
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestRequests(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run the PostgreSQL integration test")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	// Shadow the real table for this connection, including a separate sequence.
	if _, err := conn.Exec(ctx, "CREATE TEMP TABLE counter (id BIGSERIAL PRIMARY KEY, time TIMESTAMPTZ NOT NULL DEFAULT NOW())"); err != nil {
		t.Fatal(err)
	}
	handler := routes(conn)
	for _, tc := range []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/requests/count", 200, `{"count":0}`},
		{"POST", "/requests", 201, `{"id":1}`},
		{"POST", "/requests", 201, `{"id":2}`},
		{"GET", "/requests/count", 200, `{"count":2}`},
		{"GET", "/requests/count", 200, `{"count":2}`},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status || strings.TrimSpace(w.Body.String()) != tc.body {
			t.Fatalf("%s %s returned %d %s, want %d %s", tc.method, tc.path, w.Code, w.Body, tc.status, tc.body)
		}
	}
}

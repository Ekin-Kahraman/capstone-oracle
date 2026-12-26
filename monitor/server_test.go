package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func exampleServer() *server {
	return &server{
		read: func(context.Context) (snapshot, error) {
			return snapshot{Updated: time.Now().Unix(), Queue: queueState{Workers: 1}}, nil
		},
		password:    "only-in-tests",
		requests:    newLimits(),
		submissions: rate.NewLimiter(0, 1),
	}
}

func post(handler http.Handler, password, pair string) int {
	req := httptest.NewRequest("POST", "/api/request", strings.NewReader(fmt.Sprintf(`{"pair":"%s"}`, pair)))
	if password != "" {
		req.Header.Set("Authorization", "Bearer "+password)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w.Code
}

func TestPublicReadAndPrivateWrite(t *testing.T) {
	forwarded := 0
	worker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/oracle/request" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request or credential forwarded")
		}
		var body map[string]string
		if json.NewDecoder(r.Body).Decode(&body) != nil || len(body) != 1 || body["pair"] != "ETH/USD" {
			t.Error("only the validated pair should reach the worker")
		}
		forwarded++
		w.WriteHeader(202)
		fmt.Fprint(w, `{"id":"from-worker","pair":"ETH/USD"}`)
	}))
	defer worker.Close()
	s := exampleServer()
	s.workerURL = worker.URL
	handler := s.routes()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/snapshot", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), s.password) {
		t.Fatal("unexpected public response")
	}
	for _, tc := range []struct {
		password, pair string
		want           int
	}{
		{"", "ETH/USD", 401},
		{"incorrect", "ETH/USD", 401},
		{s.password, "UNKNOWN", 400},
		{s.password, "ETH/USD", 202},
		{s.password, "ETH/USD", 429},
	} {
		if got := post(handler, tc.password, tc.pair); got != tc.want {
			t.Errorf("got %d, want %d", got, tc.want)
		}
	}
	if forwarded != 1 {
		t.Fatalf("forwarded %d requests", forwarded)
	}
}

func TestReadOnly(t *testing.T) {
	s := exampleServer()
	handler := s.routes()
	password := s.password
	s.password = ""
	if post(handler, password, "SOL/USD") != 403 {
		t.Fatal("missing server password must disable writes")
	}
	s.password = password
	s.read = func(context.Context) (snapshot, error) { return snapshot{}, errors.New("internal error") }
	if post(handler, password, "SOL/USD") != 503 {
		t.Fatal("unavailable infrastructure must stop writes")
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/snapshot", nil))
	if w.Code != 503 || strings.Contains(w.Body.String(), "internal error") {
		t.Fatal("invalid offline response")
	}
}

func TestPasswordRateLimit(t *testing.T) {
	handler := exampleServer().routes()
	for i := 0; i < 6; i++ {
		if post(handler, "wrong", "ETH/USD") != 401 {
			t.Fatal("expected rejected password")
		}
	}
	if post(handler, "wrong", "ETH/USD") != 429 {
		t.Fatal("expected rate limit")
	}
}

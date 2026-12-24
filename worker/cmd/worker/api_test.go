package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ekin-Kahraman/capstone/worker/internal/queue"
)

func TestOracleRequestRateLimit(t *testing.T) {
	var jobs []queue.Job
	s := apiServer{publish: func(_ context.Context, job queue.Job) error {
		jobs = append(jobs, job)
		return nil
	}}
	handler := s.routes()
	post := func(addr string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/oracle/request", strings.NewReader(`{"pair":"ETH/USD"}`))
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}

	for i := 0; i < 20; i++ {
		w := post("192.0.2.1:1234")
		if w.Code != http.StatusAccepted {
			t.Fatalf("request %d returned %d", i+1, w.Code)
		}
		var result queue.Job
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.ID == "" || result.Pair != "ETH/USD" || result != jobs[i] {
			t.Fatalf("unexpected queued job or response %s", w.Body)
		}
	}
	if w := post("192.0.2.1:5678"); w.Code != http.StatusTooManyRequests || len(jobs) != 20 {
		t.Fatalf("expected rejection before publishing, got %d and %d jobs", w.Code, len(jobs))
	}
	if w := post("192.0.2.2:1234"); w.Code != http.StatusAccepted {
		t.Fatalf("a second IP got %d", w.Code)
	}
}

func TestOracleRequestErrors(t *testing.T) {
	attempts := 0
	s := apiServer{publish: func(_ context.Context, job queue.Job) error {
		attempts++
		return errors.New("queue unavailable")
	}}
	handler := s.routes()
	for _, test := range []struct {
		method, body string
		want         int
	}{
		{"GET", "", http.StatusMethodNotAllowed},
		{"POST", `{"pair":`, http.StatusBadRequest},
		{"POST", `{"pair":"UNKNOWN"}`, http.StatusBadRequest},
		{"POST", `{"pair":"BTC/USD"}`, http.StatusServiceUnavailable},
	} {
		r := httptest.NewRequest(test.method, "/oracle/request", strings.NewReader(test.body))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != test.want {
			t.Errorf("%s %q returned %d, want %d", test.method, test.body, w.Code, test.want)
		}
	}
	if attempts != 1 {
		t.Errorf("got %d publish attempts, want 1", attempts)
	}
}

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/Ekin-Kahraman/capstone/worker/internal/middleware"
	"github.com/Ekin-Kahraman/capstone/worker/internal/queue"
)

type apiServer struct {
	publish func(context.Context, queue.Job) error
}

func (s *apiServer) routes() http.Handler {
	mux := http.NewServeMux()
	rateLimiter := middleware.NewRateLimiter(10, 20) // 10 rps, burst 20
	mux.Handle("/oracle/request", rateLimiter.Middleware(http.HandlerFunc(s.handleOracleRequest)))

	// This server accepts direct connections without a trusted reverse proxy.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-Forwarded-For")
		mux.ServeHTTP(w, r)
	})
}

func (s *apiServer) handleOracleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}

	var job queue.Job
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil || json.Unmarshal(body, &job) != nil || simulatePrice(job.Pair) == 0 {
		http.Error(w, "expected a supported pair in JSON", http.StatusBadRequest)
		return
	}
	if job.ID == "" {
		job.ID = rand.Text()
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := s.publish(ctx, job); err != nil {
		http.Error(w, "could not queue request", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(job)
}

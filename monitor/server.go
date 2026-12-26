package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type server struct {
	read                func(context.Context) (snapshot, error)
	password, workerURL string
	requests            *limits
	submissions         *rate.Limiter

	// Share one short-lived observation between dashboard visitors.
	mu   sync.Mutex
	last snapshot
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/snapshot", s.show)
	mux.HandleFunc("POST /api/request", s.submit)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	return mux
}

func (s *server) observe(ctx context.Context) (snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(time.Unix(s.last.Updated, 0)) < 4*time.Second {
		return s.last, nil
	}
	data, err := s.read(ctx)
	if err != nil {
		return snapshot{}, err
	}
	data.Writable = s.password != "" && data.Queue.Workers > 0
	s.last = data
	return data, nil
}

func (s *server) show(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := timeout(r)
	defer cancel()
	w.Header().Set("Cache-Control", "no-store")
	data, err := s.observe(ctx)
	if err != nil {
		http.Error(w, "Live data unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (s *server) submit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.password == "" {
		http.Error(w, "Read-only mode", http.StatusForbidden)
		return
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !s.requests.allow(host) {
		http.Error(w, "Please wait before trying again", 429)
		return
	}
	auth := r.Header.Get("Authorization")
	if subtle.ConstantTimeCompare([]byte(auth), []byte("Bearer "+s.password)) != 1 {
		http.Error(w, "Invalid demo password", 401)
		return
	}
	var request struct {
		Pair string `json:"pair"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if json.NewDecoder(r.Body).Decode(&request) != nil || !slices.Contains(pairs, request.Pair) {
		http.Error(w, "Unsupported price pair", 400)
		return
	}
	if !s.submissions.Allow() {
		http.Error(w, "Please wait before trying again", 429)
		return
	}

	ctx, cancel := timeout(r)
	defer cancel()
	data, err := s.observe(ctx)
	if err != nil || !data.Writable {
		http.Error(w, "Read-only mode", 503)
		return
	}

	// Forward only the pair. The demo password stays here.
	body, _ := json.Marshal(request)
	upstream, err := http.NewRequestWithContext(ctx, "POST", s.workerURL+"/oracle/request", bytes.NewReader(body))
	if err != nil {
		http.Error(w, "Worker unavailable", 502)
		return
	}
	upstream.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(upstream)
	if err != nil {
		http.Error(w, "Worker unavailable", 502)
		return
	}
	defer res.Body.Close()
	if res.StatusCode == 429 {
		http.Error(w, "Worker rate limit reached", 429)
		return
	}
	var accepted struct {
		ID   string `json:"id"`
		Pair string `json:"pair"`
	}
	if res.StatusCode != 202 || json.NewDecoder(res.Body).Decode(&accepted) != nil || accepted.ID == "" || accepted.Pair != request.Pair {
		http.Error(w, "Worker did not accept the job", 502)
		return
	}
	s.mu.Lock()
	s.last = snapshot{}
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(accepted)
}

// Limit password attempts at the gateway even when the worker is offline.
type limits struct {
	mu   sync.Mutex
	byIP map[string]*rate.Limiter
}

func newLimits() *limits { return &limits{byIP: make(map[string]*rate.Limiter)} }

func (l *limits) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	limiter := l.byIP[ip]
	if limiter == nil {
		for key, entry := range l.byIP {
			if entry.Tokens() >= float64(entry.Burst()) {
				delete(l.byIP, key)
			}
		}
		limiter = rate.NewLimiter(rate.Every(10*time.Second), 6)
		l.byIP[ip] = limiter
	}
	return limiter.Allow()
}

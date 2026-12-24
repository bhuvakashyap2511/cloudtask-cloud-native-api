package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/kashyapbhuva/cloudtask/internal/tasks"
)

type api struct {
	store    *tasks.Store
	requests atomic.Uint64
}
type taskInput struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	a := &api{store: tasks.NewStore()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /metrics", a.metrics)
	mux.HandleFunc("/api/v1/tasks", a.collection)
	mux.HandleFunc("/api/v1/tasks/", a.item)
	server := &http.Server{Addr: env("PORT", "8080"), Handler: a.logging(mux, logger), ReadHeaderTimeout: 5 * time.Second}
	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	go func() {
		<-stop.Done()
		ctx, c := context.WithTimeout(context.Background(), 10*time.Second)
		defer c()
		_ = server.Shutdown(ctx)
	}()
	logger.Info("CloudTask API starting", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func (a *api) collection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.store.List())
	case http.MethodPost:
		var in taskInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Title) == "" {
			writeError(w, http.StatusBadRequest, "title is required and body must be valid JSON")
			return
		}
		writeJSON(w, http.StatusCreated, a.store.Create(strings.TrimSpace(in.Title)))
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (a *api) item(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/v1/tasks/"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "task ID must be a positive integer")
		return
	}
	switch r.Method {
	case http.MethodGet:
		t, e := a.store.Get(id)
		if e != nil {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		writeJSON(w, http.StatusOK, t)
	case http.MethodPut:
		var in taskInput
		if e := json.NewDecoder(r.Body).Decode(&in); e != nil || strings.TrimSpace(in.Title) == "" {
			writeError(w, http.StatusBadRequest, "title is required and body must be valid JSON")
			return
		}
		t, e := a.store.Update(id, strings.TrimSpace(in.Title), in.Done)
		if e != nil {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		writeJSON(w, http.StatusOK, t)
	case http.MethodDelete:
		if e := a.store.Delete(id); e != nil {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (a *api) metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = w.Write([]byte("# HELP cloudtask_http_requests_total Total HTTP requests handled.\n# TYPE cloudtask_http_requests_total counter\ncloudtask_http_requests_total " + strconv.FormatUint(a.requests.Load(), 10) + "\n"))
}

func (a *api) logging(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		a.requests.Add(1)
		next.ServeHTTP(w, r)
		logger.Info("http request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
	})
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

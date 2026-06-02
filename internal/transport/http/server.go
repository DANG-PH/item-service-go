package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type HealthServer struct {
	log *slog.Logger
	srv *http.Server
}

func NewHealthServer(log *slog.Logger, port string) *HealthServer {
	h := &HealthServer{log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.handleHealth)
	h.srv = &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, // chống slowloris
	}
	return h
}

// handleHealth match NestJS: GET /health -> 200 {"success": true}
func (h *HealthServer) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
}

func (h *HealthServer) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		h.log.Info("http healthcheck listening", "addr", h.srv.Addr)
		err := h.srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return h.srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

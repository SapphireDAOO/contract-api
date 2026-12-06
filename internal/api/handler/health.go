package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

const readinessTimeout = 3 * time.Second

type blockNumberReader interface {
	BlockNumber(ctx context.Context) (uint64, error)
}

type HealthHandler struct {
	Chain blockNumberReader
}

func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {
	writeHealth(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
	defer cancel()

	block, err := h.Chain.BlockNumber(ctx)
	if err != nil {
		slog.Warn("readiness check failed", "check", "rpc", "error", err)
		writeHealth(w, http.StatusServiceUnavailable, map[string]any{
			"status": "unavailable",
			"rpc":    "unreachable",
		})
		return
	}

	writeHealth(w, http.StatusOK, map[string]any{"status": "ok", "block": block})
}

func writeHealth(w http.ResponseWriter, status int, body map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("writing the response failed", "error", err)
	}
}

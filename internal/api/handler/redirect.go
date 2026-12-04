package handler

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/SapphireDAOO/contract-api/internal/httpx"
)

func (h *ContractHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	target := os.Getenv("REDIRECTION")
	if target == "" {
		slog.ErrorContext(r.Context(), "redirect failed", "reason", "REDIRECTION env var not set",
			"method", r.Method, "path", r.URL.Path)
		httpx.WriteHTTPErrorWithStatus(w,
			http.StatusInternalServerError,
			ErrRedirectNotConfigured,
			"redirect is not configured",
		)
		return
	}

	http.Redirect(w, r, target, http.StatusFound)
}

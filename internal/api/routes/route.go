package routes

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/SapphireDAOO/contract-api/internal/api/handler"
	"github.com/SapphireDAOO/contract-api/internal/api/middleware"
)

type Router struct {
	mux *http.ServeMux
}

func (r *Router) POST(path string, handler http.HandlerFunc) {
	pattern := fmt.Sprintf("POST %s", path)
	r.mux.HandleFunc(pattern, handler)
}

func (r *Router) GET(path string, handler http.HandlerFunc) {
	pattern := fmt.Sprintf("GET %s", path)
	r.mux.Handle(pattern, handler)
}

func (r *Router) OPTIONS(path string, handler http.HandlerFunc) {
	pattern := fmt.Sprintf("OPTIONS %s", path)
	r.mux.HandleFunc(pattern, handler)
}

const v1 = "/v1"

const (
	feeReceivers = v1 + "/fee-receivers"

	notes     = v1 + "/notes"
	notesOpen = notes + "/open"

	authNonce  = v1 + "/auth/nonce"
	authVerify = v1 + "/auth/verify"
)

func Route(contractHandler *handler.ContractHandler, health *handler.HealthHandler) http.Handler {
	router := Router{mux: http.NewServeMux()}

	router.GET("/health", health.Live)
	router.GET("/ready", health.Ready)

	router.GET("/{$}", func(w http.ResponseWriter, r *http.Request) {
		response := map[string]string{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		}
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			slog.Error("writing the response failed", "error", err)
		}
	})

	router.POST(v1+"/invoices", middleware.AccessControlMiddleWare(contractHandler.CreateInvoice))
	router.GET(v1+"/invoices/{invoiceId}", contractHandler.GetInvoiceData)
	router.POST(v1+"/invoices/{invoiceId}/release", middleware.AccessControlMiddleWare(contractHandler.Release))
	router.POST(v1+"/invoices/{invoiceId}/cancel", middleware.AccessControlMiddleWare(contractHandler.Cancel))
	router.POST(v1+"/invoices/{invoiceId}/refund", middleware.AccessControlMiddleWare(contractHandler.Refund))
	router.POST(v1+"/invoices/{invoiceId}/disputes", middleware.AccessControlMiddleWare(contractHandler.CreateDispute))
	router.POST(v1+"/invoices/{invoiceId}/disputes/resolution", middleware.AccessControlMiddleWare(contractHandler.HandleDispute))
	router.GET(v1+"/settlements/status", contractHandler.HandleSettlement)
	router.GET(v1+"/exchangeRate", middleware.CORS(contractHandler.ExchangeRate))
	router.GET(v1+"/redirect", contractHandler.Redirect)

	router.POST(feeReceivers, middleware.CORS(contractHandler.CreateFeeReceivers))
	router.OPTIONS(feeReceivers, middleware.Preflight)

	router.GET(authNonce, middleware.CORS(contractHandler.AuthNonce))
	router.POST(authVerify, middleware.CORS(contractHandler.SignIn))
	router.OPTIONS(authVerify, middleware.Preflight)

	signedIn := func(next http.HandlerFunc) http.HandlerFunc {
		return middleware.CORS(middleware.RequireSession(contractHandler.Auth, next))
	}

	router.POST(notes, signedIn(contractHandler.WriteNote))
	router.OPTIONS(notes, middleware.Preflight)
	router.POST(notesOpen, signedIn(contractHandler.OpenNote))
	router.OPTIONS(notesOpen, middleware.Preflight)

	return middleware.Logging(router.mux.ServeHTTP)
}

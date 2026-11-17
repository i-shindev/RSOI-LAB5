package api

import (
	"log/slog"
	"net/http"
	"time"

	"lab5/auth"
)

func NewRouter(verifier *auth.Verifier, h *Handlers) http.Handler {
	const cancelPayment = "DELETE /api/v1/payments/{paymentUid}"
	mux := http.NewServeMux()
	mux.HandleFunc("GET /manage/health", h.health)
	mux.HandleFunc("POST /api/v1/payments", h.createPayment)
	mux.HandleFunc("GET /api/v1/payments/{paymentUid}", h.getPayment)
	mux.HandleFunc(cancelPayment, h.cancelPayment)
	return logRequests(verifier.ProtectAPIWithCompensation(mux, cancelPayment))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration", time.Since(started),
		)
	})
}

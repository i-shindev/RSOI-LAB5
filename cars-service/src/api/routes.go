package api

import (
	"log/slog"
	"net/http"
	"time"

	"lab5/auth"
)

func NewRouter(verifier *auth.Verifier, h *Handlers) http.Handler {
	const releaseReservation = "DELETE /api/v1/cars/{carUid}/reservation"
	mux := http.NewServeMux()
	mux.HandleFunc("GET /manage/health", h.health)
	mux.HandleFunc("GET /api/v1/cars", h.listCars)
	mux.HandleFunc("GET /api/v1/cars/{carUid}", h.getCar)
	mux.HandleFunc("POST /api/v1/cars/{carUid}/reservation", h.reserveCar)
	mux.HandleFunc(releaseReservation, h.releaseCar)
	return logRequests(verifier.ProtectAPIWithCompensation(mux, releaseReservation))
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

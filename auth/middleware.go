package auth

import (
	"context"
	"io"
	"net/http"
	"strings"
)

type identityKey struct{}

type identity struct {
	subject string
	token   string
}

func Subject(ctx context.Context) string {
	principal, _ := ctx.Value(identityKey{}).(identity)
	return principal.subject
}

func BearerToken(ctx context.Context) string {
	principal, _ := ctx.Value(identityKey{}).(identity)
	return principal.token
}

// WithBearerToken supplies a credential for an outgoing request.
func WithBearerToken(ctx context.Context, token string) context.Context {
	principal, _ := ctx.Value(identityKey{}).(identity)
	principal.token = token
	return context.WithValue(ctx, identityKey{}, principal)
}

func (v *Verifier) ProtectAPI(next http.Handler) http.Handler {
	return v.protectAPI(next, nil)
}

// ProtectAPIWithCompensation permits the configured service client on one registered route.
func (v *Verifier) ProtectAPIWithCompensation(mux *http.ServeMux, route string) http.Handler {
	return v.protectAPI(mux, func(r *http.Request) bool {
		_, matched := mux.Handler(r)
		return matched == route
	})
}

func (v *Verifier) protectAPI(next http.Handler, allowsCompensation func(*http.Request) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if !strings.HasPrefix(path, "/api/") || path == "/api/v1/authorize" || path == "/api/v1/callback" {
			next.ServeHTTP(w, r)
			return
		}

		headers := r.Header.Values("Authorization")
		if len(headers) != 1 {
			WriteUnauthorized(w)
			return
		}
		parts := strings.Fields(headers[0])
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			WriteUnauthorized(w)
			return
		}
		claims, err := v.verify(parts[1])
		if err != nil {
			WriteUnauthorized(w)
			return
		}
		if claims.isMachine() && (allowsCompensation == nil ||
			!claims.permitsCompensation(v.compensationClientID) || !allowsCompensation(r)) {
			WriteUnauthorized(w)
			return
		}

		ctx := context.WithValue(r.Context(), identityKey{}, identity{subject: claims.Subject, token: parts[1]})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func WriteUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	io.WriteString(w, "{\"message\":\"Unauthorized\"}\n")
}

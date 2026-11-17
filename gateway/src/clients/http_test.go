package clients

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"gateway/src/domain"
	"lab5/auth"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestClientForwardsBearerTokenAndReportsUnauthorized(t *testing.T) {
	const token = "caller-token"
	client := newClient("test service", "http://upstream.example", time.Second)
	client.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("Authorization = %q, want Bearer caller-token", got)
		}
		return &http.Response{StatusCode: http.StatusUnauthorized, Body: http.NoBody}, nil
	})
	ctx := auth.WithBearerToken(context.Background(), token)
	for range 5 {
		if err := client.do(ctx, request{method: http.MethodGet, path: "/api/v1/test"}, nil); !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("error = %v, want ErrUnauthorized", err)
		}
	}
}

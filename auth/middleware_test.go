package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestProtectAPI(t *testing.T) {
	const (
		issuer   = "https://tenant.example/"
		audience = "https://rsoi-lab5.example"
		subject  = "auth0|test-user"
		kid      = "signing-key"
	)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks, err := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kid": kid, "kty": "RSA", "use": "sig", "alg": "RS256",
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}}})
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := newVerifier(issuer, audience, string(jwks))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	valid := accessClaims{RegisteredClaims: jwt.RegisteredClaims{
		Issuer: issuer, Subject: subject, Audience: jwt.ClaimStrings{audience, issuer + "userinfo"},
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}}
	sign := func(claims accessClaims, kid string, method jwt.SigningMethod, signingKey any) string {
		t.Helper()
		token := jwt.NewWithClaims(method, claims)
		token.Header["kid"] = kid
		raw, err := token.SignedString(signingKey)
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + raw
	}
	withClaims := func(change func(*accessClaims)) string {
		claims := valid
		change(&claims)
		return sign(claims, kid, jwt.SigningMethodRS256, key)
	}
	validHeader := sign(valid, kid, jwt.SigningMethodRS256, key)
	for _, tc := range []struct {
		name    string
		headers []string
		want    int
	}{
		{"valid multiple audiences", []string{validHeader}, http.StatusOK},
		{"missing", nil, http.StatusUnauthorized},
		{"duplicate header", []string{validHeader, validHeader}, http.StatusUnauthorized},
		{"malformed", []string{"Bearer invalid"}, http.StatusUnauthorized},
		{"wrong scheme", []string{"Basic credentials"}, http.StatusUnauthorized},
		{"unknown key", []string{sign(valid, "unknown", jwt.SigningMethodRS256, key)}, http.StatusUnauthorized},
		{"wrong signature", []string{sign(valid, kid, jwt.SigningMethodRS256, otherKey)}, http.StatusUnauthorized},
		{"wrong algorithm", []string{sign(valid, kid, jwt.SigningMethodHS256, []byte("test secret"))}, http.StatusUnauthorized},
		{"wrong issuer", []string{withClaims(func(c *accessClaims) { c.Issuer = "https://other.example/" })}, http.StatusUnauthorized},
		{"wrong audience", []string{withClaims(func(c *accessClaims) { c.Audience = jwt.ClaimStrings{issuer + "userinfo"} })}, http.StatusUnauthorized},
		{"missing expiration", []string{withClaims(func(c *accessClaims) { c.ExpiresAt = nil })}, http.StatusUnauthorized},
		{"expired", []string{withClaims(func(c *accessClaims) { c.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute)) })}, http.StatusUnauthorized},
		{"missing subject", []string{withClaims(func(c *accessClaims) { c.Subject = "" })}, http.StatusUnauthorized},
		{"machine token", []string{withClaims(func(c *accessClaims) { c.GrantType = "client-credentials" })}, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := verifier.ProtectAPI(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := Subject(r.Context()); got != subject {
					t.Errorf("subject = %q, want %q", got, subject)
				}
				if got := BearerToken(r.Context()); "Bearer "+got != validHeader {
					t.Error("request context does not contain the original token")
				}
				w.WriteHeader(http.StatusOK)
			}))
			req := httptest.NewRequest(http.MethodGet, "/api/v1/cars", nil)
			for _, header := range tc.headers {
				req.Header.Add("Authorization", header)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Errorf("status = %d, want %d", res.Code, tc.want)
			}
			if tc.want == http.StatusUnauthorized && res.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Error("401 response does not include a Bearer challenge")
			}
		})
	}
}

func TestProtectAPIExemptions(t *testing.T) {
	verifier := &Verifier{}
	handler := verifier.ProtectAPI(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for path, want := range map[string]int{
		"/manage/health":           http.StatusNoContent,
		"/api/v1/authorize":        http.StatusNoContent,
		"/api/v1/callback":         http.StatusNoContent,
		"/api/v1/callback/private": http.StatusUnauthorized,
	} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != want {
			t.Errorf("%s status = %d, want %d", path, res.Code, want)
		}
	}
}

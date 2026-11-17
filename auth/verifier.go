package auth

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type Verifier struct {
	parser               *jwt.Parser
	keys                 map[string]*rsa.PublicKey
	compensationClientID string
}

const CompensationScope = "compensate:rental"

type accessClaims struct {
	jwt.RegisteredClaims
	GrantType       string `json:"gty"`
	SubjectProfile  string `json:"sub_profile"`
	AuthorizedParty string `json:"azp"`
	ClientID        string `json:"client_id"`
	Scope           string `json:"scope"`
}

func Load() (*Verifier, error) {
	verifier, err := newVerifier(os.Getenv("OIDC_ISSUER"), os.Getenv("OIDC_AUDIENCE"), os.Getenv("OIDC_JWKS"))
	if err != nil {
		return nil, err
	}
	verifier.compensationClientID = os.Getenv("OIDC_COMPENSATION_CLIENT_ID")
	return verifier, nil
}

func newVerifier(issuer, audience, jwks string) (*Verifier, error) {
	if strings.TrimSpace(issuer) == "" || strings.TrimSpace(audience) == "" || strings.TrimSpace(jwks) == "" {
		return nil, errors.New("OIDC_ISSUER, OIDC_AUDIENCE and OIDC_JWKS are required")
	}
	keys, err := parseKeys(jwks)
	if err != nil {
		return nil, err
	}
	return &Verifier{
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
			jwt.WithIssuer(issuer),
			jwt.WithAudience(audience),
			jwt.WithExpirationRequired(),
		),
		keys: keys,
	}, nil
}

func (v *Verifier) verify(rawToken string) (accessClaims, error) {
	var claims accessClaims
	if _, err := v.parser.ParseWithClaims(rawToken, &claims, v.signingKey); err != nil {
		return accessClaims{}, err
	}
	if strings.TrimSpace(claims.Subject) == "" {
		return accessClaims{}, errors.New("token subject is missing")
	}
	return claims, nil
}

func (c accessClaims) isMachine() bool {
	return c.GrantType == "client-credentials" || strings.HasSuffix(c.Subject, "@clients") ||
		(c.SubjectProfile != "" && c.SubjectProfile != "user")
}

func (c accessClaims) permitsCompensation(clientID string) bool {
	return clientID != "" && c.Subject == clientID+"@clients" &&
		(c.AuthorizedParty == clientID || c.ClientID == clientID) &&
		slices.Contains(strings.Fields(c.Scope), CompensationScope)
}

func (v *Verifier) signingKey(token *jwt.Token) (any, error) {
	kid, _ := token.Header["kid"].(string)
	if key := v.keys[kid]; key != nil {
		return key, nil
	}
	return nil, errors.New("token signing key not found in JWKS")
}

func parseKeys(jwks string) (map[string]*rsa.PublicKey, error) {
	var keySet struct {
		Keys []struct {
			ID        string `json:"kid"`
			Type      string `json:"kty"`
			Use       string `json:"use"`
			Algorithm string `json:"alg"`
			Modulus   string `json:"n"`
			Exponent  string `json:"e"`
		} `json:"keys"`
	}
	if err := json.Unmarshal([]byte(jwks), &keySet); err != nil {
		return nil, fmt.Errorf("parse OIDC_JWKS: %w", err)
	}
	keys := make(map[string]*rsa.PublicKey)
	for _, key := range keySet.Keys {
		if key.Type != "RSA" || (key.Use != "" && key.Use != "sig") ||
			(key.Algorithm != "" && key.Algorithm != "RS256") {
			continue
		}
		publicKey, err := rsaPublicKey(key.Modulus, key.Exponent)
		if err != nil || key.ID == "" {
			return nil, errors.New("OIDC_JWKS contains an invalid RSA signing key")
		}
		if _, exists := keys[key.ID]; exists {
			return nil, errors.New("OIDC_JWKS contains duplicate RSA signing key IDs")
		}
		keys[key.ID] = publicKey
	}
	if len(keys) == 0 {
		return nil, errors.New("OIDC_JWKS contains no RS256 signing keys")
	}
	return keys, nil
}

func rsaPublicKey(modulus, exponent string) (*rsa.PublicKey, error) {
	modulusBytes, modulusErr := base64.RawURLEncoding.DecodeString(modulus)
	exponentBytes, exponentErr := base64.RawURLEncoding.DecodeString(exponent)
	n := new(big.Int).SetBytes(modulusBytes)
	e := new(big.Int).SetBytes(exponentBytes)
	if modulusErr != nil || exponentErr != nil || n.BitLen() < 2048 || n.Bit(0) != 1 ||
		e.BitLen() > 31 || e.Int64() < 3 || e.Bit(0) != 1 {
		return nil, errors.New("invalid RSA modulus or exponent")
	}
	return &rsa.PublicKey{N: n, E: int(e.Int64())}, nil
}

package jwt_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/EthanShen10086/voxera-kit/auth"
	"github.com/EthanShen10086/voxera-kit/auth/jwt"
)

const secret = "test-secret-key-32-chars-minimum!!"

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// signRaw builds a token the way voxera's auth service does (stdlib HS256).
func signRaw(t *testing.T, alg string, payload map[string]any, key string) string {
	t.Helper()
	hb, _ := json.Marshal(map[string]string{"alg": alg, "typ": "JWT"})
	pb, _ := json.Marshal(payload)
	in := b64(hb) + "." + b64(pb)
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte(in))
	return in + "." + b64(m.Sum(nil))
}

func TestRoundTrip(t *testing.T) {
	a := jwt.New(auth.Config{Secret: secret, Issuer: "finera", AccessTokenTTL: time.Hour})
	ctx := context.Background()
	pair, err := a.GenerateToken(ctx, &auth.Claims{
		UserID: "u1", Roles: []string{"admin"}, Permissions: []string{"read"},
		Metadata: map[string]any{"email": "a@example.com", "tenant_id": "t1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" || pair.TokenType != "Bearer" {
		t.Fatalf("bad pair: %+v", pair)
	}
	c, err := a.Authenticate(ctx, pair.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != "u1" || len(c.Roles) != 1 || c.Roles[0] != "admin" || len(c.Permissions) != 1 {
		t.Fatalf("claims mismatch: %+v", c)
	}
	if c.Metadata["email"] != "a@example.com" || c.Metadata["tenant_id"] != "t1" {
		t.Fatalf("metadata mismatch: %+v", c.Metadata)
	}
	if c.IssuedAt.IsZero() || c.ExpiresAt.IsZero() {
		t.Fatalf("iat/exp not populated: %+v", c)
	}
	if _, err := a.Authenticate(ctx, "Bearer "+pair.AccessToken); err != nil {
		t.Fatalf("bearer prefix: %v", err)
	}
	// A refresh token must not be accepted as an access token.
	if _, err := a.Authenticate(ctx, pair.RefreshToken); err == nil {
		t.Fatal("refresh token accepted as access token")
	}
	np, err := a.RefreshToken(ctx, pair.RefreshToken)
	if err != nil || np.AccessToken == "" {
		t.Fatalf("refresh: %v", err)
	}
	if _, err := a.RefreshToken(ctx, pair.AccessToken); err == nil {
		t.Fatal("access token accepted for refresh")
	}
}

func TestVoxeraStyleClaims(t *testing.T) {
	a := jwt.New(auth.Config{Secret: secret, Algorithm: "HS256"})
	now := time.Now().Unix()
	tok := signRaw(t, "HS256", map[string]any{
		"sub": "u2", "email": "b@example.com", "role": "editor", "tenant_id": "t2",
		"iss": "voxera", "exp": now + 600, "iat": now,
	}, secret)
	c, err := a.Authenticate(context.Background(), tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != "u2" || len(c.Roles) != 1 || c.Roles[0] != "editor" {
		t.Fatalf("claims: %+v", c)
	}
	if c.Metadata["email"] != "b@example.com" || c.Metadata["tenant_id"] != "t2" || c.Metadata["iss"] != "voxera" {
		t.Fatalf("metadata: %+v", c.Metadata)
	}
}

func TestRejects(t *testing.T) {
	ctx := context.Background()
	a := jwt.New(auth.Config{Secret: secret, Issuer: "pulsera"})
	now := time.Now().Unix()
	good := map[string]any{"sub": "u", "iss": "pulsera", "exp": now + 600}

	cases := map[string]string{
		"empty":         "",
		"garbage":       "token",
		"malformed":     "a.b",
		"wrong secret":  signRaw(t, "HS256", good, "another-secret"),
		"alg none":      signRaw(t, "none", good, secret),
		"alg mismatch":  signRaw(t, "HS512", good, secret),
		"expired":       signRaw(t, "HS256", map[string]any{"sub": "u", "iss": "pulsera", "exp": now - 10}, secret),
		"nbf future":    signRaw(t, "HS256", map[string]any{"sub": "u", "iss": "pulsera", "exp": now + 600, "nbf": now + 300}, secret),
		"issuer":        signRaw(t, "HS256", map[string]any{"sub": "u", "iss": "other", "exp": now + 600}, secret),
		"missing iss":   signRaw(t, "HS256", map[string]any{"sub": "u", "exp": now + 600}, secret),
		"bad signature": signRaw(t, "HS256", good, secret) + "x",
	}
	for name, tok := range cases {
		if c, err := a.Authenticate(ctx, tok); err == nil {
			t.Errorf("%s: expected error, got claims %+v", name, c)
		}
	}
	if _, err := a.Authenticate(ctx, cases["expired"]); !errors.Is(err, jwt.ErrExpiredToken) {
		t.Errorf("expired: want ErrExpiredToken, got %v", err)
	}
	if _, err := a.Authenticate(ctx, signRaw(t, "HS256", good, secret)); err != nil {
		t.Errorf("valid token rejected: %v", err)
	}

	empty := jwt.New(auth.Config{})
	if _, err := empty.Authenticate(ctx, signRaw(t, "HS256", good, "")); !errors.Is(err, jwt.ErrNotConfigured) {
		t.Errorf("empty secret: %v", err)
	}
	if _, err := empty.GenerateToken(ctx, &auth.Claims{UserID: "u"}); !errors.Is(err, jwt.ErrNotConfigured) {
		t.Errorf("empty secret generate: %v", err)
	}
	rs := jwt.New(auth.Config{Secret: secret, Algorithm: "RS256"})
	if _, err := rs.GenerateToken(ctx, &auth.Claims{UserID: "u"}); !errors.Is(err, jwt.ErrUnsupportedAlg) {
		t.Errorf("RS256: %v", err)
	}
}

func TestRevoke(t *testing.T) {
	ctx := context.Background()
	a := jwt.New(auth.Config{Secret: secret})
	pair, err := a.GenerateToken(ctx, &auth.Claims{UserID: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.RevokeToken(ctx, pair.AccessToken); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Authenticate(ctx, pair.AccessToken); !errors.Is(err, jwt.ErrRevokedToken) {
		t.Fatalf("revoked token: %v", err)
	}
}

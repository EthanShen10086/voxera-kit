// Package jwt provides a JSON Web Token implementation of [auth.Authenticator].
//
// Tokens are signed and verified with HMAC (HS256 by default; HS384 and HS512
// are also supported). Verification is fail-closed: malformed tokens, tokens
// signed with any other algorithm (including "none"), bad signatures, expired
// tokens, not-yet-valid tokens, issuer mismatches and revoked tokens are all
// rejected with an error. An empty signing secret is always rejected.
package jwt

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"strings"
	"sync"
	"time"

	"github.com/EthanShen10086/voxera-kit/auth"
)

// Errors returned by the JWT adapter.
var (
	ErrNotConfigured  = errors.New("jwt: signing secret is not configured")
	ErrInvalidToken   = errors.New("jwt: invalid token")
	ErrExpiredToken   = errors.New("jwt: token expired")
	ErrRevokedToken   = errors.New("jwt: token revoked")
	ErrUnsupportedAlg = errors.New("jwt: unsupported signing algorithm")
)

const (
	defaultAccessTTL  = time.Hour
	defaultRefreshTTL = 7 * 24 * time.Hour
	tokenTypeAccess   = "access"
	tokenTypeRefresh  = "refresh"
)

// Adapter implements [auth.Authenticator] using signed JWTs.
type Adapter struct {
	cfg auth.Config
	now func() time.Time

	mu      sync.Mutex
	revoked map[string]time.Time // token digest -> expiry
}

// New creates a JWT [Adapter] with the supplied configuration.
func New(cfg auth.Config) *Adapter {
	return &Adapter{cfg: cfg, now: time.Now, revoked: make(map[string]time.Time)}
}

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

func (a *Adapter) algorithm() (string, func() hash.Hash, error) {
	alg := strings.ToUpper(strings.TrimSpace(a.cfg.Algorithm))
	switch alg {
	case "", "HS256":
		return "HS256", sha256.New, nil
	case "HS384":
		return "HS384", sha512.New384, nil
	case "HS512":
		return "HS512", sha512.New, nil
	default:
		return "", nil, fmt.Errorf("%w: %s", ErrUnsupportedAlg, alg)
	}
}

func (a *Adapter) sign(alg string, h func() hash.Hash, input string) []byte {
	m := hmac.New(h, []byte(a.cfg.Secret))
	m.Write([]byte(input))
	return m.Sum(nil)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func digest(token string) string {
	s := sha256.Sum256([]byte(token))
	return string(s[:])
}

func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return b64(b), nil
}

func (a *Adapter) issue(claims *auth.Claims, typ string, ttl time.Duration) (string, time.Time, error) {
	alg, h, err := a.algorithm()
	if err != nil {
		return "", time.Time{}, err
	}
	now := a.now().UTC()
	exp := now.Add(ttl)
	jti, err := randomID()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("jwt: generate id: %w", err)
	}

	payload := map[string]any{}
	for k, v := range claims.Metadata {
		payload[k] = v
	}
	if claims.UserID != "" {
		payload["sub"] = claims.UserID
	}
	if len(claims.Roles) > 0 {
		payload["roles"] = claims.Roles
		// Keep compatibility with consumers that read a single "role" claim.
		if _, ok := payload["role"]; !ok {
			payload["role"] = claims.Roles[0]
		}
	}
	if len(claims.Permissions) > 0 {
		payload["permissions"] = claims.Permissions
	}
	if a.cfg.Issuer != "" {
		payload["iss"] = a.cfg.Issuer
	}
	payload["iat"] = now.Unix()
	payload["exp"] = exp.Unix()
	payload["jti"] = jti
	payload["token_use"] = typ

	hb, err := json.Marshal(header{Alg: alg, Typ: "JWT"})
	if err != nil {
		return "", time.Time{}, err
	}
	pb, err := json.Marshal(payload)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("jwt: encode claims: %w", err)
	}
	input := b64(hb) + "." + b64(pb)
	return input + "." + b64(a.sign(alg, h, input)), exp, nil
}

func (a *Adapter) isRevoked(token string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	for k, exp := range a.revoked {
		if !exp.IsZero() && now.After(exp) {
			delete(a.revoked, k)
		}
	}
	_, ok := a.revoked[digest(token)]
	return ok
}

// verify parses and validates token and returns its raw payload.
func (a *Adapter) verify(token string) (map[string]any, error) {
	if a.cfg.Secret == "" {
		return nil, ErrNotConfigured
	}
	alg, h, err := a.algorithm()
	if err != nil {
		return nil, err
	}
	token = strings.TrimSpace(token)
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		token = strings.TrimSpace(token[len("bearer "):])
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return nil, ErrInvalidToken
	}
	hb, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var hdr header
	if err := json.Unmarshal(hb, &hdr); err != nil {
		return nil, ErrInvalidToken
	}
	if hdr.Alg != alg {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedAlg, hdr.Alg)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}
	if !hmac.Equal(sig, a.sign(alg, h, parts[0]+"."+parts[1])) {
		return nil, ErrInvalidToken
	}
	pb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	dec := json.NewDecoder(strings.NewReader(string(pb)))
	dec.UseNumber()
	var payload map[string]any
	if err := dec.Decode(&payload); err != nil || payload == nil {
		return nil, ErrInvalidToken
	}

	now := a.now().Unix()
	if exp, ok, err := numericDate(payload["exp"]); err != nil {
		return nil, ErrInvalidToken
	} else if ok && now >= exp {
		return nil, ErrExpiredToken
	}
	if nbf, ok, err := numericDate(payload["nbf"]); err != nil {
		return nil, ErrInvalidToken
	} else if ok && now < nbf {
		return nil, ErrInvalidToken
	}
	if a.cfg.Issuer != "" {
		if iss, _ := payload["iss"].(string); iss != a.cfg.Issuer {
			return nil, ErrInvalidToken
		}
	}
	if a.isRevoked(token) {
		return nil, ErrRevokedToken
	}
	return payload, nil
}

func numericDate(v any) (int64, bool, error) {
	switch n := v.(type) {
	case nil:
		return 0, false, nil
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true, nil
		}
		f, err := n.Float64()
		if err != nil {
			return 0, false, err
		}
		return int64(f), true, nil
	default:
		return 0, false, errors.New("invalid numeric date")
	}
}

func stringClaim(p map[string]any, key string) string {
	s, _ := p[key].(string)
	return s
}

func stringList(v any) []string {
	switch t := v.(type) {
	case string:
		if t == "" {
			return nil
		}
		return []string{t}
	case []any:
		out := make([]string, 0, len(t))
		for _, e := range t {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func toClaims(p map[string]any) *auth.Claims {
	c := &auth.Claims{
		UserID:      stringClaim(p, "sub"),
		Roles:       stringList(p["roles"]),
		Permissions: stringList(p["permissions"]),
		Metadata:    map[string]any{},
	}
	if c.UserID == "" {
		c.UserID = stringClaim(p, "user_id")
	}
	if len(c.Roles) == 0 {
		c.Roles = stringList(p["role"])
	}
	if iat, ok, err := numericDate(p["iat"]); ok && err == nil {
		c.IssuedAt = time.Unix(iat, 0).UTC()
	}
	if exp, ok, err := numericDate(p["exp"]); ok && err == nil {
		c.ExpiresAt = time.Unix(exp, 0).UTC()
	}
	for _, k := range []string{"email", "tenant_id"} {
		if v, ok := p[k]; ok {
			c.Metadata[k] = v
		}
	}
	for k, v := range p {
		switch k {
		case "sub", "user_id", "roles", "role", "permissions", "iat", "exp", "nbf", "email", "tenant_id":
		default:
			c.Metadata[k] = v
		}
	}
	return c
}

// Authenticate parses and validates a JWT, returning the embedded claims.
func (a *Adapter) Authenticate(ctx context.Context, token string) (*auth.Claims, error) {
	p, err := a.verify(token)
	if err != nil {
		return nil, err
	}
	if use := stringClaim(p, "token_use"); use == tokenTypeRefresh {
		return nil, ErrInvalidToken
	}
	return toClaims(p), nil
}

func ttlOr(d, def time.Duration) time.Duration {
	if d <= 0 {
		return def
	}
	return d
}

// GenerateToken signs a new JWT pair from the provided claims.
func (a *Adapter) GenerateToken(ctx context.Context, claims *auth.Claims) (*auth.TokenPair, error) {
	if a.cfg.Secret == "" {
		return nil, ErrNotConfigured
	}
	if claims == nil {
		return nil, fmt.Errorf("%w: nil claims", ErrInvalidToken)
	}
	access, exp, err := a.issue(claims, tokenTypeAccess, ttlOr(a.cfg.AccessTokenTTL, defaultAccessTTL))
	if err != nil {
		return nil, err
	}
	refresh, _, err := a.issue(claims, tokenTypeRefresh, ttlOr(a.cfg.RefreshTokenTTL, defaultRefreshTTL))
	if err != nil {
		return nil, err
	}
	return &auth.TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresAt: exp, TokenType: "Bearer"}, nil
}

// RefreshToken validates a refresh token and issues a fresh pair.
func (a *Adapter) RefreshToken(ctx context.Context, refreshToken string) (*auth.TokenPair, error) {
	p, err := a.verify(refreshToken)
	if err != nil {
		return nil, err
	}
	if use := stringClaim(p, "token_use"); use != "" && use != tokenTypeRefresh {
		return nil, ErrInvalidToken
	}
	return a.GenerateToken(ctx, toClaims(p))
}

// RevokeToken adds a token to the in-memory revocation list.
func (a *Adapter) RevokeToken(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return ErrInvalidToken
	}
	var exp time.Time
	// Best effort: keep the entry until the token would expire anyway.
	if parts := strings.Split(token, "."); len(parts) == 3 {
		if pb, err := base64.RawURLEncoding.DecodeString(parts[1]); err == nil {
			var p map[string]any
			dec := json.NewDecoder(strings.NewReader(string(pb)))
			dec.UseNumber()
			if dec.Decode(&p) == nil {
				if e, ok, err := numericDate(p["exp"]); ok && err == nil {
					exp = time.Unix(e, 0)
				}
			}
		}
	}
	a.mu.Lock()
	a.revoked[digest(token)] = exp
	a.mu.Unlock()
	return nil
}

var _ auth.Authenticator = (*Adapter)(nil)

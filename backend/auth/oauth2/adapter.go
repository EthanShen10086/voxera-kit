// Package oauth2 provides an implementation of [auth.Authenticator].
package oauth2

import (
	"context"
	"errors"

	"github.com/EthanShen10086/voxera-kit/auth"
)

// ErrNotImplemented is returned by every method of this stub adapter. The
// adapter fails closed so that callers can never mistake an unimplemented
// verification for a successful authentication.
var ErrNotImplemented = errors.New("oauth2: adapter not implemented")

// Adapter implements [auth.Authenticator]. It is a stub: every method fails closed.
type Adapter struct {
	cfg auth.Config
}

// New creates an [Adapter] with the supplied configuration.
func New(cfg auth.Config) *Adapter {
	return &Adapter{cfg: cfg}
}

// Authenticate always fails closed until the adapter is implemented.
func (a *Adapter) Authenticate(ctx context.Context, token string) (*auth.Claims, error) {
	return nil, ErrNotImplemented
}

// GenerateToken always fails closed until the adapter is implemented.
func (a *Adapter) GenerateToken(ctx context.Context, claims *auth.Claims) (*auth.TokenPair, error) {
	return nil, ErrNotImplemented
}

// RefreshToken always fails closed until the adapter is implemented.
func (a *Adapter) RefreshToken(ctx context.Context, refreshToken string) (*auth.TokenPair, error) {
	return nil, ErrNotImplemented
}

// RevokeToken always fails closed until the adapter is implemented.
func (a *Adapter) RevokeToken(ctx context.Context, token string) error {
	return ErrNotImplemented
}

var _ auth.Authenticator = (*Adapter)(nil)

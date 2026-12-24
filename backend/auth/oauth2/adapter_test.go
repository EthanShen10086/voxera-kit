package oauth2_test

import (
	"context"
	"errors"
	"testing"

	"github.com/EthanShen10086/voxera-kit/auth"
	"github.com/EthanShen10086/voxera-kit/auth/oauth2"
)

func TestStubFailsClosed(t *testing.T) {
	a := oauth2.New(auth.Config{Issuer: "https://issuer"})
	ctx := context.Background()
	if c, err := a.Authenticate(ctx, "token"); !errors.Is(err, oauth2.ErrNotImplemented) || c != nil {
		t.Fatalf("Authenticate must fail closed, got claims=%+v err=%v", c, err)
	}
	if p, err := a.GenerateToken(ctx, &auth.Claims{UserID: "u"}); !errors.Is(err, oauth2.ErrNotImplemented) || p != nil {
		t.Fatalf("GenerateToken must fail closed, got %v", err)
	}
	if p, err := a.RefreshToken(ctx, "refresh"); !errors.Is(err, oauth2.ErrNotImplemented) || p != nil {
		t.Fatalf("RefreshToken must fail closed, got %v", err)
	}
	if err := a.RevokeToken(ctx, "token"); !errors.Is(err, oauth2.ErrNotImplemented) {
		t.Fatalf("RevokeToken must fail closed, got %v", err)
	}
}

package logger

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactFields(t *testing.T) {
	in := []Field{
		{Key: "password", Value: "hunter2"},
		{Key: "Authorization", Value: "Bearer abc"},
		{Key: "API_KEY", Value: "k"},
		{Key: "refresh_token", Value: "r"},
		{Key: "client_secret", Value: "s"},
		{Key: "user_id", Value: "u1"},
	}
	out := RedactFields(in)
	for _, f := range out[:5] {
		if f.Value != RedactedValue {
			t.Errorf("%s not redacted: %v", f.Key, f.Value)
		}
	}
	if out[5].Value != "u1" {
		t.Errorf("user_id should not be redacted")
	}
	if in[0].Value != "hunter2" {
		t.Errorf("input slice was modified")
	}
	if RedactFields(nil) != nil {
		t.Errorf("nil slice should stay nil")
	}
}

func TestSlogAdapterRedacts(t *testing.T) {
	var out bytes.Buffer
	s := NewSlogAdapter(slog.NewJSONHandler(&out, nil))
	s.Info("login", Field{Key: "password", Value: "hunter2"}, Field{Key: "user", Value: "alice"})
	s.With(Field{Key: "api_key", Value: "topsecret"}).Warn("call", Field{Key: "token", Value: "tok-123"})
	got := out.String()
	for _, leak := range []string{"hunter2", "topsecret", "tok-123"} {
		if strings.Contains(got, leak) {
			t.Errorf("secret %q leaked into logs: %s", leak, got)
		}
	}
	if !strings.Contains(got, "alice") || !strings.Contains(got, RedactedValue) {
		t.Errorf("unexpected log output: %s", got)
	}
}

func TestZapLoggerRedacts(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "zap.log")
	z, err := NewZapLogger(WithOutputPaths(logPath))
	if err != nil {
		t.Fatal(err)
	}
	z.Error("db", Field{Key: "db_password", Value: "pw-xyz"}, Field{Key: "host", Value: "db1"})
	z.With(Field{Key: "secret", Value: "shh"}).Info("x")
	_ = z.logger.Sync()
	data, err := os.ReadFile(logPath) //nolint:gosec // test reads log file under t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, leak := range []string{"pw-xyz", "shh"} {
		if strings.Contains(got, leak) {
			t.Errorf("secret %q leaked into logs: %s", leak, got)
		}
	}
	if !strings.Contains(got, "db1") {
		t.Errorf("non-sensitive field missing: %s", got)
	}
}

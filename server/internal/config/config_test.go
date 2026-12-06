package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsAndEnvOverrides(t *testing.T) {
	tmp := t.TempDir()
	envPath := filepath.Join(tmp, ".env")
	err := os.WriteFile(envPath, []byte(`
# comment line
PORT=4123
TRUST_PROXY=false
COOKIE_SECURE=true
SESSION_TTL_DAYS=14
ALLOW_REGISTRATION=false
DATA_DIR=./custom-data
STATIC_DIR=./custom-static
`), 0o600)
	if err != nil {
		t.Fatalf("write .env: %v", err)
	}

	origWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	keys := []string{"PORT", "TRUST_PROXY", "COOKIE_SECURE", "SESSION_TTL_DAYS", "ALLOW_REGISTRATION", "DATA_DIR", "STATIC_DIR"}
	for _, k := range keys {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
	// Pre-set PORT to verify existing env var is NOT overwritten by .env
	t.Setenv("PORT", "5555")

	cfg := Load()
	if cfg.Port != 5555 {
		t.Errorf("expected PORT=5555 from env, got %d", cfg.Port)
	}
	if cfg.TrustProxy != false {
		t.Errorf("expected TrustProxy=false from .env")
	}
	if cfg.CookieSecure != CookieSecureTrue {
		t.Errorf("expected CookieSecure=true, got %q", cfg.CookieSecure)
	}
	if cfg.SessionTTLDays != 14 {
		t.Errorf("expected SessionTTLDays=14, got %d", cfg.SessionTTLDays)
	}
	if cfg.AllowRegistration != false {
		t.Errorf("expected AllowRegistration=false")
	}
	if cfg.DataDir != filepath.Join(tmp, "custom-data") {
		t.Errorf("unexpected DataDir: %q", cfg.DataDir)
	}
	if cfg.StaticDir != filepath.Join(tmp, "custom-static") {
		t.Errorf("unexpected StaticDir: %q", cfg.StaticDir)
	}
}

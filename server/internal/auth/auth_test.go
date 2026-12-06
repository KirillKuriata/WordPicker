package auth

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wordpicker/server/internal/config"
	"wordpicker/server/internal/db"
	"wordpicker/server/internal/fsrs"
)

func TestPasswordHashingAndVerification(t *testing.T) {
	hash1, err := HashPassword("s3cr3tPass!")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	hash2, err := HashPassword("s3cr3tPass!")
	if err != nil {
		t.Fatalf("HashPassword 2: %v", err)
	}
	if !strings.HasPrefix(hash1, "scrypt$") {
		t.Errorf("expected scrypt$ prefix, got %q", hash1)
	}
	if hash1 == hash2 {
		t.Errorf("expected unique salt per hash")
	}
	if !VerifyPassword("s3cr3tPass!", hash1) {
		t.Errorf("expected VerifyPassword to succeed")
	}
	if VerifyPassword("wrong", hash1) {
		t.Errorf("expected VerifyPassword to fail on wrong password")
	}
	if VerifyPassword("s3cr3tPass!", "invalid-format") {
		t.Errorf("expected VerifyPassword to fail on malformed hash")
	}
}

func TestSessionLifecycleAndExpiry(t *testing.T) {
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer database.Close()

	now := fsrs.FormatISO(time.Now().UTC())
	res, err := database.Exec(`INSERT INTO users (email, name, password_hash, created_at) VALUES ('u@test.com', 'User', 'hash', ?)`, now)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	uid, _ := res.LastInsertId()

	token, _, err := CreateSession(database, uid, 7)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	user, err := GetUserBySessionToken(database, token)
	if err != nil || user == nil || user.Email != "u@test.com" {
		t.Fatalf("expected valid session user, got user=%+v err=%v", user, err)
	}

	// Expire session manually and confirm cleanup
	past := fsrs.FormatISO(time.Now().UTC().Add(-1 * time.Hour))
	if _, err := database.Exec(`UPDATE sessions SET expires_at = ?`, past); err != nil {
		t.Fatalf("expire session: %v", err)
	}
	expiredUser, err := GetUserBySessionToken(database, token)
	if err != nil || expiredUser != nil {
		t.Fatalf("expected nil user for expired session, got %+v err=%v", expiredUser, err)
	}
	var count int
	_ = database.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&count)
	if count != 0 {
		t.Errorf("expected expired session to be deleted, remaining=%d", count)
	}
}

func TestShouldUseSecureCookie(t *testing.T) {
	reqHTTP := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	reqForwarded := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	reqForwarded.Header.Set("X-Forwarded-Proto", "https, http")
	reqTLS := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	reqTLS.TLS = &tls.ConnectionState{}

	autoCfg := config.AppConfig{CookieSecure: config.CookieSecureAuto, TrustProxy: true}
	if ShouldUseSecureCookie(reqHTTP, autoCfg) {
		t.Errorf("plain HTTP should not be secure in auto mode")
	}
	if !ShouldUseSecureCookie(reqForwarded, autoCfg) {
		t.Errorf("X-Forwarded-Proto: https should be secure when TrustProxy=true")
	}
	if !ShouldUseSecureCookie(reqTLS, autoCfg) {
		t.Errorf("direct TLS should be secure")
	}

	noProxyCfg := config.AppConfig{CookieSecure: config.CookieSecureAuto, TrustProxy: false}
	if ShouldUseSecureCookie(reqForwarded, noProxyCfg) {
		t.Errorf("X-Forwarded-Proto should be ignored when TrustProxy=false")
	}

	if !ShouldUseSecureCookie(reqHTTP, config.AppConfig{CookieSecure: config.CookieSecureTrue}) {
		t.Errorf("CookieSecure=true must force secure")
	}
	if ShouldUseSecureCookie(reqTLS, config.AppConfig{CookieSecure: config.CookieSecureFalse}) {
		t.Errorf("CookieSecure=false must disable secure")
	}
}

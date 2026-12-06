package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/scrypt"

	"wordpicker/server/internal/config"
	"wordpicker/server/internal/fsrs"
)

const (
	SessionCookieName = "wp_session"

	// Match Node.js crypto.scrypt default parameters (N=16384, r=8, p=1, keyLen=64)
	// so existing SQLite databases created by Node remain 100% compatible!
	scryptN      = 16384
	scryptR      = 8
	scryptP      = 1
	scryptKeyLen = 64
	saltBytes    = 16
)

var emailRegex = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type User struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func IsValidEmail(email string) bool {
	return len(email) <= 254 && emailRegex.MatchString(email)
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	derived, err := scrypt.Key([]byte(password), salt, scryptN, scryptR, scryptP, scryptKeyLen)
	if err != nil {
		return "", fmt.Errorf("scrypt key: %w", err)
	}
	return fmt.Sprintf("scrypt$%s$%s", hex.EncodeToString(salt), hex.EncodeToString(derived)), nil
}

func VerifyPassword(password, storedHash string) bool {
	parts := strings.Split(storedHash, "$")
	if len(parts) != 3 || parts[0] != "scrypt" {
		return false
	}
	saltHex, hashHex := parts[1], parts[2]
	if saltHex == "" || hashHex == "" {
		return false
	}
	salt, err := hex.DecodeString(saltHex)
	if err != nil || len(salt) == 0 {
		return false
	}
	expected, err := hex.DecodeString(hashHex)
	if err != nil || len(expected) != scryptKeyLen {
		return false
	}

	derived, err := scrypt.Key([]byte(password), salt, scryptN, scryptR, scryptP, scryptKeyLen)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(derived, expected) == 1
}

func HashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func GenerateSessionToken() (token string, tokenHash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate session token: %w", err)
	}
	token = hex.EncodeToString(buf)
	return token, HashSessionToken(token), nil
}

func ShouldUseSecureCookie(r *http.Request, cfg config.AppConfig) bool {
	if cfg.CookieSecure == config.CookieSecureTrue {
		return true
	}
	if cfg.CookieSecure == config.CookieSecureFalse {
		return false
	}
	if r.TLS != nil {
		return true
	}
	if cfg.TrustProxy {
		protoHeader := r.Header.Get("X-Forwarded-Proto")
		if protoHeader != "" {
			first := strings.ToLower(strings.TrimSpace(strings.Split(protoHeader, ",")[0]))
			if first == "https" {
				return true
			}
		}
	}
	return false
}

func SetSessionCookie(w http.ResponseWriter, r *http.Request, token string, expiresAt time.Time, cfg config.AppConfig) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt.UTC(),
		HttpOnly: true,
		Secure:   ShouldUseSecureCookie(r, cfg),
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearSessionCookie(w http.ResponseWriter, r *http.Request, cfg config.AppConfig) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0).UTC(),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   ShouldUseSecureCookie(r, cfg),
		SameSite: http.SameSiteLaxMode,
	})
}

func CreateSession(database *sql.DB, userID int64, ttlDays int) (string, time.Time, error) {
	token, tokenHash, err := GenerateSessionToken()
	if err != nil {
		return "", time.Time{}, err
	}
	now := time.Now().UTC()
	expiresAt := now.Add(time.Duration(ttlDays) * 24 * time.Hour)

	_, err = database.Exec(
		`INSERT INTO sessions (user_id, token_hash, expires_at, created_at)
		 VALUES (?, ?, ?, ?)`,
		userID, tokenHash, fsrs.FormatISO(expiresAt), fsrs.FormatISO(now),
	)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, expiresAt, nil
}

func DeleteSession(database *sql.DB, token string) error {
	tokenHash := HashSessionToken(token)
	_, err := database.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func GetUserBySessionToken(database *sql.DB, token string) (*User, error) {
	if len(token) < 16 {
		return nil, nil
	}
	tokenHash := HashSessionToken(token)

	var (
		user      User
		expiresAt string
		sessionID int64
	)
	err := database.QueryRow(
		`SELECT u.id, u.email, u.name, u.created_at, s.expires_at, s.id
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = ?`,
		tokenHash,
	).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt, &expiresAt, &sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	expTime, err := fsrs.ParseISO(expiresAt)
	if err != nil || !expTime.After(time.Now().UTC()) {
		_, _ = database.Exec(`DELETE FROM sessions WHERE id = ?`, sessionID)
		return nil, nil
	}

	return &user, nil
}

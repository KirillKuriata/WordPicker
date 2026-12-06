package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"wordpicker/server/internal/auth"
	"wordpicker/server/internal/fsrs"
)

func (s *Server) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"user": currentUser(r),
	})
}

func (s *Server) handleAuthRegister(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.AllowRegistration {
		writeError(w, http.StatusForbidden, "Регистрация новых аккаунтов отключена администратором")
		return
	}

	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	email := auth.NormalizeEmail(body.Email)
	if !auth.IsValidEmail(email) {
		writeError(w, http.StatusBadRequest, "Укажите корректный email")
		return
	}
	passLen := utf8.RuneCountInString(body.Password)
	if passLen < 6 {
		writeError(w, http.StatusBadRequest, "Пароль должен быть не короче 6 символов")
		return
	}
	if passLen > 200 {
		writeError(w, http.StatusBadRequest, "Пароль слишком длинный")
		return
	}

	name := strings.TrimSpace(body.Name)
	if name == "" {
		if at := strings.IndexByte(email, '@'); at > 0 {
			name = email[:at]
		} else {
			name = "Пользователь"
		}
	}
	if runes := []rune(name); len(runes) > 80 {
		name = string(runes[:80])
	}

	var existingID int64
	err := s.db.QueryRow(`SELECT id FROM users WHERE email = ?`, email).Scan(&existingID)
	if err == nil {
		writeError(w, http.StatusConflict, "Этот email уже зарегистрирован")
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		log.Printf("[WordPicker] register check error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	passwordHash, err := auth.HashPassword(body.Password)
	if err != nil {
		log.Printf("[WordPicker] hash password error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	createdAt := fsrs.FormatISO(time.Now().UTC())
	res, err := s.db.Exec(
		`INSERT INTO users (email, name, password_hash, created_at)
		 VALUES (?, ?, ?, ?)`,
		email, name, passwordHash, createdAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "Этот email уже зарегистрирован")
			return
		}
		log.Printf("[WordPicker] insert user error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	userID, _ := res.LastInsertId()
	token, expiresAt, err := auth.CreateSession(s.db, userID, s.cfg.SessionTTLDays)
	if err != nil {
		log.Printf("[WordPicker] create session error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	auth.SetSessionCookie(w, r, token, expiresAt, s.cfg)
	writeJSON(w, http.StatusCreated, map[string]any{
		"user": User{
			ID:        userID,
			Email:     email,
			Name:      name,
			CreatedAt: createdAt,
		},
	})
}

func (s *Server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	email := auth.NormalizeEmail(body.Email)
	if email == "" || body.Password == "" {
		writeError(w, http.StatusBadRequest, "Укажите email и пароль")
		return
	}

	var (
		user         User
		passwordHash string
	)
	err := s.db.QueryRow(
		`SELECT id, email, name, password_hash, created_at FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.Email, &user.Name, &passwordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "Неверный email или пароль")
		return
	}
	if err != nil {
		log.Printf("[WordPicker] login query error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	if !auth.VerifyPassword(body.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "Неверный email или пароль")
		return
	}

	token, expiresAt, err := auth.CreateSession(s.db, user.ID, s.cfg.SessionTTLDays)
	if err != nil {
		log.Printf("[WordPicker] login session error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	auth.SetSessionCookie(w, r, token, expiresAt, s.cfg)
	writeJSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.SessionCookieName); err == nil && cookie.Value != "" {
		_ = auth.DeleteSession(s.db, cookie.Value)
	}
	auth.ClearSessionCookie(w, r, s.cfg)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"wordpicker/server/internal/auth"
	"wordpicker/server/internal/config"
)

const maxJSONBodyBytes = 10 << 20 // 10 MiB

type contextKey string

const userContextKey contextKey = "wp_user"

type Server struct {
	db  *sql.DB
	cfg config.AppConfig
}

func NewHandler(database *sql.DB, cfg config.AppConfig) http.Handler {
	s := &Server{db: database, cfg: cfg}

	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":        true,
			"algorithm": "FSRS-5",
		})
	})

	// Auth
	mux.HandleFunc("GET /api/auth/me", s.handleAuthMe)
	mux.HandleFunc("POST /api/auth/register", s.handleAuthRegister)
	mux.HandleFunc("POST /api/auth/login", s.handleAuthLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleAuthLogout)

	// Decks & CSV (protected)
	mux.Handle("GET /api/decks", s.requireAuth(http.HandlerFunc(s.handleListDecks)))
	mux.Handle("POST /api/decks", s.requireAuth(http.HandlerFunc(s.handleCreateDeck)))
	mux.Handle("POST /api/decks/sample", s.requireAuth(http.HandlerFunc(s.handleCreateSampleDeck)))
	mux.Handle("PATCH /api/decks/{id}", s.requireAuth(http.HandlerFunc(s.handleUpdateDeck)))
	mux.Handle("DELETE /api/decks/{id}", s.requireAuth(http.HandlerFunc(s.handleDeleteDeck)))
	mux.Handle("POST /api/import-csv/preview", s.requireAuth(http.HandlerFunc(s.handlePreviewCsv)))
	mux.Handle("POST /api/decks/{id}/import-csv", s.requireAuth(http.HandlerFunc(s.handleImportCsv)))
	mux.Handle("GET /api/decks/{id}/export-csv", s.requireAuth(http.HandlerFunc(s.handleExportCsv)))

	// Cards (protected)
	mux.Handle("GET /api/decks/{id}/cards", s.requireAuth(http.HandlerFunc(s.handleListCards)))
	mux.Handle("POST /api/decks/{id}/cards", s.requireAuth(http.HandlerFunc(s.handleCreateCard)))
	mux.Handle("PATCH /api/cards/{id}", s.requireAuth(http.HandlerFunc(s.handleUpdateCard)))
	mux.Handle("DELETE /api/cards/{id}", s.requireAuth(http.HandlerFunc(s.handleDeleteCard)))

	// Study & Stats (protected)
	mux.Handle("GET /api/decks/{id}/study", s.requireAuth(http.HandlerFunc(s.handleStudyQueue)))
	mux.Handle("POST /api/cards/{id}/review", s.requireAuth(http.HandlerFunc(s.handleReviewCard)))
	mux.Handle("GET /api/stats", s.requireAuth(http.HandlerFunc(s.handleStats)))

	// Unknown /api routes
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Маршрут API не знайдено")
	})

	// Static SPA fallback if client/dist/index.html exists
	indexHtmlPath := filepath.Join(cfg.StaticDir, "index.html")
	if _, err := os.Stat(indexHtmlPath); err == nil {
		fileServer := http.FileServer(http.Dir(cfg.StaticDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api") {
				writeError(w, http.StatusNotFound, "Маршрут API не знайдено")
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				http.NotFound(w, r)
				return
			}

			cleaned := path.Clean("/" + r.URL.Path)
			candidate := filepath.Join(cfg.StaticDir, filepath.FromSlash(strings.TrimPrefix(cleaned, "/")))
			if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
				if strings.HasPrefix(cleaned, "/assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "public, max-age=3600")
				}
				fileServer.ServeHTTP(w, r)
				return
			}

			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, indexHtmlPath)
		})
	}

	return s.securityHeaders(s.attachUser(mux))
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-XSS-Protection", "0")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) attachUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var user *auth.User
		if cookie, err := r.Cookie(auth.SessionCookieName); err == nil && cookie.Value != "" {
			u, lookupErr := auth.GetUserBySessionToken(s.db, cookie.Value)
			if lookupErr != nil {
				log.Printf("[WordPicker] session lookup error: %v", lookupErr)
			} else {
				user = u
			}
		}
		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func currentUser(r *http.Request) *auth.User {
	val, _ := r.Context().Value(userContextKey).(*auth.User)
	return val
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r) == nil {
			writeError(w, http.StatusUnauthorized, "Потрібна авторизація")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("[WordPicker] writeJSON error: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(dst)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return true
		}
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "Розмір запиту перевищує допустимий ліміт (10 МБ)")
			return false
		}
		writeError(w, http.StatusBadRequest, "Некоректний формат JSON у тілі запиту")
		return false
	}
	return true
}

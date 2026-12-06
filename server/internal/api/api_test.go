package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wordpicker/server/internal/config"
	"wordpicker/server/internal/csvutil"
	"wordpicker/server/internal/db"
	"wordpicker/server/internal/fsrs"
)

type testEnv struct {
	ts     *httptest.Server
	client *http.Client
}

func newTestEnv(t *testing.T, overrides func(*config.AppConfig)) *testEnv {
	t.Helper()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	cfg := config.AppConfig{
		Port:              0,
		DataDir:           t.TempDir(),
		TrustProxy:        true,
		CookieSecure:      config.CookieSecureAuto,
		SessionTTLDays:    30,
		AllowRegistration: true,
		StaticDir:         filepath.Join(t.TempDir(), "nonexistent"),
	}
	if overrides != nil {
		overrides(&cfg)
	}

	ts := httptest.NewServer(NewHandler(database, cfg))
	t.Cleanup(ts.Close)

	return &testEnv{
		ts:     ts,
		client: newCookieClient(t),
	}
}

func newCookieClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	return &http.Client{Jar: jar}
}

func doJSON(t *testing.T, client *http.Client, method, url string, payload any) (*http.Response, []byte) {
	t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp, raw
}

func TestHealthAndAuthLifecycle(t *testing.T) {
	env := newTestEnv(t, nil)

	// Health + security headers
	resp, raw := doJSON(t, env.client, http.MethodGet, env.ts.URL+"/api/health", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d, body = %s", resp.StatusCode, raw)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("missing security header X-Content-Type-Options")
	}
	var health struct {
		OK        bool   `json:"ok"`
		Algorithm string `json:"algorithm"`
	}
	_ = json.Unmarshal(raw, &health)
	if !health.OK || health.Algorithm != "FSRS-5" {
		t.Errorf("unexpected health payload: %+v", health)
	}

	// Unauthenticated /api/auth/me returns 200 {user: null}
	resp, raw = doJSON(t, env.client, http.MethodGet, env.ts.URL+"/api/auth/me", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"user":null`) {
		t.Fatalf("unexpected /me response: %d %s", resp.StatusCode, raw)
	}

	// Protected endpoint returns 401
	resp, _ = doJSON(t, env.client, http.MethodGet, env.ts.URL+"/api/decks", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /api/decks, got %d", resp.StatusCode)
	}

	// Validation errors on register
	resp, _ = doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/auth/register", map[string]string{
		"email": "not-an-email", "password": "secret123",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 on bad email, got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/auth/register", map[string]string{
		"email": "alice@example.com", "password": "123",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 on short password, got %d", resp.StatusCode)
	}

	// Successful registration
	resp, raw = doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/auth/register", map[string]string{
		"email": "Alice@Example.com", "password": "password123", "name": "Алиса",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", resp.StatusCode, raw)
	}
	var regResp struct {
		User User `json:"user"`
	}
	_ = json.Unmarshal(raw, &regResp)
	if regResp.User.Email != "alice@example.com" || regResp.User.Name != "Алиса" {
		t.Errorf("unexpected registered user: %+v", regResp.User)
	}

	// Duplicate registration returns 409
	resp, _ = doJSON(t, newCookieClient(t), http.MethodPost, env.ts.URL+"/api/auth/register", map[string]string{
		"email": "alice@example.com", "password": "password123",
	})
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("expected 409 on duplicate email, got %d", resp.StatusCode)
	}

	// /api/auth/me now returns user
	resp, raw = doJSON(t, env.client, http.MethodGet, env.ts.URL+"/api/auth/me", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"alice@example.com"`) {
		t.Fatalf("expected authenticated /me, got %d %s", resp.StatusCode, raw)
	}

	// Logout clears session
	resp, _ = doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/auth/logout", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("logout status = %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, env.client, http.MethodGet, env.ts.URL+"/api/decks", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", resp.StatusCode)
	}

	// Login with wrong password -> 401
	resp, _ = doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/auth/login", map[string]string{
		"email": "alice@example.com", "password": "wrong",
	})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 on wrong password, got %d", resp.StatusCode)
	}

	// Login with correct password -> 200
	resp, raw = doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/auth/login", map[string]string{
		"email": "ALICE@example.com", "password": "password123",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"Алиса"`) {
		t.Fatalf("expected 200 on login, got %d %s", resp.StatusCode, raw)
	}
}

func TestRegistrationDisabled(t *testing.T) {
	env := newTestEnv(t, func(cfg *config.AppConfig) {
		cfg.AllowRegistration = false
	})
	resp, _ := doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/auth/register", map[string]string{
		"email": "blocked@example.com", "password": "password123",
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 when AllowRegistration=false, got %d", resp.StatusCode)
	}
}

func TestDecksCardsCsvStudyStatsAndUserIsolation(t *testing.T) {
	env := newTestEnv(t, nil)

	// Register User A
	resp, _ := doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/auth/register", map[string]string{
		"email": "usera@example.com", "password": "password123", "name": "User A",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register user A failed: %d", resp.StatusCode)
	}

	// Register User B
	clientB := newCookieClient(t)
	resp, _ = doJSON(t, clientB, http.MethodPost, env.ts.URL+"/api/auth/register", map[string]string{
		"email": "userb@example.com", "password": "password123", "name": "User B",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register user B failed: %d", resp.StatusCode)
	}

	// User A creates sample deck
	resp, raw := doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/decks/sample", nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("sample deck status = %d %s", resp.StatusCode, raw)
	}
	var sampleResp struct {
		Deck DeckSummary `json:"deck"`
	}
	_ = json.Unmarshal(raw, &sampleResp)
	if sampleResp.Deck.TotalCards != 12 || sampleResp.Deck.DueCount != 12 {
		t.Errorf("expected 12 cards in sample deck, got %+v", sampleResp.Deck)
	}

	// User B must NOT see User A's deck or access it
	resp, raw = doJSON(t, clientB, http.MethodGet, env.ts.URL+"/api/decks", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"decks":[]`) {
		t.Errorf("expected empty decks array [] for user B, got %d %s", resp.StatusCode, raw)
	}
	resp, _ = doJSON(t, clientB, http.MethodGet, fmt.Sprintf("%s/api/decks/%d/cards", env.ts.URL, sampleResp.Deck.ID), nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("user B should get 404 accessing user A's deck, got %d", resp.StatusCode)
	}

	// User A creates custom deck, updates it, adds/edits/searches/deletes a card
	resp, raw = doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/decks", map[string]string{
		"name": "Английский", "description": "Фразы",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create deck failed: %d %s", resp.StatusCode, raw)
	}
	var deckResp struct {
		Deck DeckSummary `json:"deck"`
	}
	_ = json.Unmarshal(raw, &deckResp)
	deckID := deckResp.Deck.ID

	resp, raw = doJSON(t, env.client, http.MethodPatch, fmt.Sprintf("%s/api/decks/%d", env.ts.URL, deckID), map[string]string{
		"name": "Английский — Словарь",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "Английский — Словарь") {
		t.Fatalf("update deck failed: %d %s", resp.StatusCode, raw)
	}

	// Add manual card
	resp, raw = doJSON(t, env.client, http.MethodPost, fmt.Sprintf("%s/api/decks/%d/cards", env.ts.URL, deckID), map[string]string{
		"front": "serendipity", "back": "счастливая случайность", "note": "Редкое слово",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create card failed: %d %s", resp.StatusCode, raw)
	}
	var cardResp struct {
		Card CardItem `json:"card"`
	}
	_ = json.Unmarshal(raw, &cardResp)

	// Search card with Cyrillic uppercase query
	resp, raw = doJSON(t, env.client, http.MethodGet, fmt.Sprintf("%s/api/decks/%d/cards?q=СЛУЧАЙНОСТЬ", env.ts.URL, deckID), nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "serendipity") {
		t.Fatalf("search card failed: %d %s", resp.StatusCode, raw)
	}

	// Update card
	resp, raw = doJSON(t, env.client, http.MethodPatch, fmt.Sprintf("%s/api/cards/%d", env.ts.URL, cardResp.Card.ID), map[string]string{
		"note": "Обновлённая заметка",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "Обновлённая заметка") {
		t.Fatalf("update card failed: %d %s", resp.StatusCode, raw)
	}

	// Delete card
	resp, _ = doJSON(t, env.client, http.MethodDelete, fmt.Sprintf("%s/api/cards/%d", env.ts.URL, cardResp.Card.ID), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete card failed: %d", resp.StatusCode)
	}

	// CSV Preview + Import + Dedupe + Export
	csvText := "\uFEFFСлово;Переклад;Приклад\n" +
		"ubiquitous;всюдисущий;\"Smartphones are ubiquitous, nowadays.\"\n" +
		"to procrastinate;відкладати на потім;Stop procrastinating.\n" +
		"nuance;нюанс;Subtle nuance\n" +
		"only-front;\n"

	resp, raw = doJSON(t, env.client, http.MethodPost, env.ts.URL+"/api/import-csv/preview", map[string]any{
		"csvText":   csvText,
		"delimiter": "auto",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("csv preview failed: %d %s", resp.StatusCode, raw)
	}
	var preview csvutil.PreviewResult
	_ = json.Unmarshal(raw, &preview)
	if preview.DetectedDelimiter != ";" || !preview.SuggestedHasHeader || preview.TotalRows != 5 {
		t.Errorf("unexpected csv preview: %+v", preview)
	}

	resp, raw = doJSON(t, env.client, http.MethodPost, fmt.Sprintf("%s/api/decks/%d/import-csv", env.ts.URL, deckID), map[string]any{
		"csvText":        csvText,
		"delimiter":      "auto",
		"skipDuplicates": true,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("csv import failed: %d %s", resp.StatusCode, raw)
	}
	var importRes CsvImportResponse
	_ = json.Unmarshal(raw, &importRes)
	if importRes.Imported != 3 || importRes.Skipped != 0 || len(importRes.Errors) != 1 {
		t.Errorf("unexpected import result: %+v", importRes)
	}

	// Re-import should skip all 3 duplicates
	resp, raw = doJSON(t, env.client, http.MethodPost, fmt.Sprintf("%s/api/decks/%d/import-csv", env.ts.URL, deckID), map[string]any{
		"csvText":        csvText,
		"delimiter":      "auto",
		"skipDuplicates": true,
	})
	_ = json.Unmarshal(raw, &importRes)
	if importRes.Imported != 0 || importRes.Skipped != 3 {
		t.Errorf("expected 3 skipped on re-import, got %+v", importRes)
	}

	// Export CSV
	resp, raw = doJSON(t, env.client, http.MethodGet, fmt.Sprintf("%s/api/decks/%d/export-csv", env.ts.URL, deckID), nil)
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(string(raw), "\uFEFFfront,back,note\r\n") {
		t.Fatalf("export csv failed: %d %q", resp.StatusCode, string(raw))
	}

	// Study queue + FSRS-5 reviews (ratings 1, 2, 3)
	ratings := []int{1, 2, 3}
	var reviewedCards []CardItem
	for _, rating := range ratings {
		resp, raw = doJSON(t, env.client, http.MethodGet, fmt.Sprintf("%s/api/decks/%d/study", env.ts.URL, deckID), nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("study queue failed: %d %s", resp.StatusCode, raw)
		}
		var study StudyResponse
		_ = json.Unmarshal(raw, &study)
		if study.Card == nil {
			t.Fatalf("expected study card for rating %d", rating)
		}
		if study.Card.Previews[1].IntervalLabel == "" || study.Card.Previews[2].IntervalLabel == "" || study.Card.Previews[3].IntervalLabel == "" {
			t.Fatalf("missing rating previews: %+v", study.Card.Previews)
		}

		resp, raw = doJSON(t, env.client, http.MethodPost, fmt.Sprintf("%s/api/cards/%d/review", env.ts.URL, study.Card.ID), map[string]any{
			"rating":     rating,
			"durationMs": 2400,
		})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("review failed: %d %s", resp.StatusCode, raw)
		}
		var rev ReviewResponse
		_ = json.Unmarshal(raw, &rev)
		reviewedCards = append(reviewedCards, rev.Card)
	}

	if reviewedCards[0].State != fsrs.StateLearning || reviewedCards[1].State != fsrs.StateLearning || reviewedCards[2].State != fsrs.StateReview {
		t.Errorf("unexpected states after 1/2/3 reviews: %+v", reviewedCards)
	}
	if !(reviewedCards[0].Stability < reviewedCards[1].Stability && reviewedCards[1].Stability < reviewedCards[2].Stability) {
		t.Errorf("expected strictly increasing stability across ratings 1 -> 2 -> 3")
	}

	// Learn-ahead should return the learning card (1 min) right away so session can finish!
	resp, raw = doJSON(t, env.client, http.MethodGet, fmt.Sprintf("%s/api/decks/%d/study", env.ts.URL, deckID), nil)
	var learnAheadStudy StudyResponse
	_ = json.Unmarshal(raw, &learnAheadStudy)
	if learnAheadStudy.Card == nil || learnAheadStudy.Card.State != fsrs.StateLearning {
		t.Errorf("expected learn-ahead learning card, got %+v", learnAheadStudy.Card)
	}

	// Stats check
	resp, raw = doJSON(t, env.client, http.MethodGet, env.ts.URL+"/api/stats", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stats failed: %d %s", resp.StatusCode, raw)
	}
	var stats StatsResponse
	_ = json.Unmarshal(raw, &stats)
	if stats.ReviewedToday != 3 || stats.CorrectToday != 2 || stats.RetentionRateToday == nil || *stats.RetentionRateToday != 67 || stats.StreakDays < 1 || stats.TotalCards != 15 {
		t.Errorf("unexpected stats: %+v", stats)
	}

	// Invalid rating returns 400
	resp, _ = doJSON(t, env.client, http.MethodPost, fmt.Sprintf("%s/api/cards/%d/review", env.ts.URL, reviewedCards[0].ID), map[string]any{
		"rating": 4,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid rating 4, got %d", resp.StatusCode)
	}
}

func TestStaticSPAServingAndAPI404(t *testing.T) {
	staticDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<html>WordPicker SPA</html>"), 0o644)
	_ = os.WriteFile(filepath.Join(staticDir, "manifest.webmanifest"), []byte(`{"name":"WordPicker"}`), 0o644)

	env := newTestEnv(t, func(cfg *config.AppConfig) {
		cfg.StaticDir = staticDir
	})

	resp, raw := doJSON(t, env.client, http.MethodGet, env.ts.URL+"/", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "WordPicker SPA") {
		t.Fatalf("GET / failed: %d %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, env.client, http.MethodGet, env.ts.URL+"/manifest.webmanifest", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"WordPicker"`) {
		t.Fatalf("GET /manifest.webmanifest failed: %d %s", resp.StatusCode, raw)
	}

	// Unknown client route falls back to index.html
	resp, raw = doJSON(t, env.client, http.MethodGet, env.ts.URL+"/decks/42", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "WordPicker SPA") {
		t.Fatalf("SPA fallback failed: %d %s", resp.StatusCode, raw)
	}

	// Unknown /api route returns JSON 404
	resp, raw = doJSON(t, env.client, http.MethodGet, env.ts.URL+"/api/does-not-exist", nil)
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(string(raw), "Маршрут API не знайдено") {
		t.Fatalf("API 404 failed: %d %s", resp.StatusCode, raw)
	}
}

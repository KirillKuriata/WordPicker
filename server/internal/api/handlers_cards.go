package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"wordpicker/server/internal/fsrs"
)

func (s *Server) handleListCards(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	deckID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некоректний ідентифікатор колоди")
		return
	}

	deck, err := getDeckSummary(s.db, deckID, user.ID, fsrs.FormatISO(time.Now().UTC()))
	if err != nil {
		log.Printf("[WordPicker] listCards deck summary error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}
	if deck == nil {
		writeError(w, http.StatusNotFound, "Колоду не знайдено")
		return
	}

	rows, err := s.db.Query(
		`SELECT `+cardSelectCols+` FROM cards WHERE deck_id = ? AND user_id = ? ORDER BY id DESC`,
		deckID, user.ID,
	)
	if err != nil {
		log.Printf("[WordPicker] listCards query error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}
	defer rows.Close()

	rawQ := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	cards := make([]CardItem, 0)
	for rows.Next() {
		card, _, err := scanCardItem(rows)
		if err != nil {
			log.Printf("[WordPicker] listCards scan error: %v", err)
			writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
			return
		}
		if rawQ != "" {
			if !strings.Contains(strings.ToLower(card.Front), rawQ) &&
				!strings.Contains(strings.ToLower(card.Back), rawQ) &&
				!strings.Contains(strings.ToLower(card.Note), rawQ) {
				continue
			}
		}
		cards = append(cards, card)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"deck":  deck,
		"cards": cards,
	})
}

func (s *Server) handleCreateCard(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	deckID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некоректний ідентифікатор колоди")
		return
	}

	var existingDeckID int64
	err := s.db.QueryRow(`SELECT id FROM decks WHERE id = ? AND user_id = ?`, deckID, user.ID).Scan(&existingDeckID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Колоду не знайдено")
		return
	}
	if err != nil {
		log.Printf("[WordPicker] createCard deck check error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}

	var body struct {
		Front string `json:"front"`
		Back  string `json:"back"`
		Note  string `json:"note"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	front := strings.TrimSpace(body.Front)
	back := strings.TrimSpace(body.Back)
	note := strings.TrimSpace(body.Note)

	if front == "" {
		writeError(w, http.StatusBadRequest, "Вкажіть текст на лицьовій стороні картки")
		return
	}
	if back == "" {
		writeError(w, http.StatusBadRequest, "Вкажіть переклад або відповідь на зворотній стороні")
		return
	}
	if utf8.RuneCountInString(front) > 2000 || utf8.RuneCountInString(back) > 2000 || utf8.RuneCountInString(note) > 2000 {
		writeError(w, http.StatusBadRequest, "Текст поля не повинен перевищувати 2000 символів")
		return
	}

	nowIso := fsrs.FormatISO(time.Now().UTC())
	res, err := s.db.Exec(
		`INSERT INTO cards (deck_id, user_id, front, back, note, state, stability, difficulty, reps, lapses, due_at, last_review_at, created_at)
		 VALUES (?, ?, ?, ?, ?, 'new', 0, 0, 0, 0, ?, NULL, ?)`,
		deckID, user.ID, front, back, note, nowIso, nowIso,
	)
	if err != nil {
		log.Printf("[WordPicker] createCard insert error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}

	_, _ = s.db.Exec(`UPDATE decks SET updated_at = ? WHERE id = ? AND user_id = ?`, nowIso, deckID, user.ID)

	cardID, _ := res.LastInsertId()
	created, _, err := scanCardItem(s.db.QueryRow(`SELECT `+cardSelectCols+` FROM cards WHERE id = ?`, cardID))
	if err != nil {
		log.Printf("[WordPicker] createCard readback error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"card": created})
}

func (s *Server) handleUpdateCard(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	cardID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некоректний ідентифікатор картки")
		return
	}

	existing, _, err := scanCardItem(
		s.db.QueryRow(`SELECT `+cardSelectCols+` FROM cards WHERE id = ? AND user_id = ?`, cardID, user.ID),
	)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Картку не знайдено")
		return
	}
	if err != nil {
		log.Printf("[WordPicker] updateCard lookup error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}

	var body struct {
		Front *string `json:"front"`
		Back  *string `json:"back"`
		Note  *string `json:"note"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	nextFront := existing.Front
	if body.Front != nil {
		nextFront = strings.TrimSpace(*body.Front)
	}
	nextBack := existing.Back
	if body.Back != nil {
		nextBack = strings.TrimSpace(*body.Back)
	}
	nextNote := existing.Note
	if body.Note != nil {
		nextNote = strings.TrimSpace(*body.Note)
	}

	if nextFront == "" {
		writeError(w, http.StatusBadRequest, "Лицьова сторона картки не може бути порожньою")
		return
	}
	if nextBack == "" {
		writeError(w, http.StatusBadRequest, "Зворотна сторона картки не може бути порожньою")
		return
	}
	if utf8.RuneCountInString(nextFront) > 2000 || utf8.RuneCountInString(nextBack) > 2000 || utf8.RuneCountInString(nextNote) > 2000 {
		writeError(w, http.StatusBadRequest, "Текст поля не повинен перевищувати 2000 символів")
		return
	}

	nowIso := fsrs.FormatISO(time.Now().UTC())
	if _, err := s.db.Exec(
		`UPDATE cards SET front = ?, back = ?, note = ? WHERE id = ? AND user_id = ?`,
		nextFront, nextBack, nextNote, cardID, user.ID,
	); err != nil {
		log.Printf("[WordPicker] updateCard exec error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}

	_, _ = s.db.Exec(`UPDATE decks SET updated_at = ? WHERE id = ? AND user_id = ?`, nowIso, existing.DeckID, user.ID)

	updated, _, err := scanCardItem(s.db.QueryRow(`SELECT `+cardSelectCols+` FROM cards WHERE id = ?`, cardID))
	if err != nil {
		log.Printf("[WordPicker] updateCard readback error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"card": updated})
}

func (s *Server) handleDeleteCard(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	cardID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некоректний ідентифікатор картки")
		return
	}

	var deckID int64
	err := s.db.QueryRow(`SELECT deck_id FROM cards WHERE id = ? AND user_id = ?`, cardID, user.ID).Scan(&deckID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Картку не знайдено")
		return
	}
	if err != nil {
		log.Printf("[WordPicker] deleteCard lookup error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}

	if _, err := s.db.Exec(`DELETE FROM cards WHERE id = ? AND user_id = ?`, cardID, user.ID); err != nil {
		log.Printf("[WordPicker] deleteCard exec error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутрішня помилка сервера")
		return
	}

	_, _ = s.db.Exec(`UPDATE decks SET updated_at = ? WHERE id = ? AND user_id = ?`, fsrs.FormatISO(time.Now().UTC()), deckID, user.ID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

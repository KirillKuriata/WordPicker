package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"wordpicker/server/internal/csvutil"
	"wordpicker/server/internal/db"
	"wordpicker/server/internal/fsrs"
)

type sampleCardSeed struct {
	Front string
	Back  string
	Note  string
}

const (
	sampleDeckName        = "Английский — базовые фразы"
	sampleDeckDescription = "Подборка полезных слов и живых фраз для быстрого старта с FSRS-5"
)

var sampleCards = []sampleCardSeed{
	{Front: "resilient", Back: "устойчивый, жизнестойкий", Note: "She remained resilient despite all the setbacks."},
	{Front: "to figure out", Back: "разобраться, понять, выяснить", Note: "We need to figure out why the build failed."},
	{Front: "Could you clarify what you mean?", Back: "Не могли бы вы уточнить, что вы имеете в виду?", Note: "Вежливая рабочая фраза для созвонов и переписки"},
	{Front: "subtle", Back: "тонкий, едва заметный", Note: "There is a subtle difference between these two options."},
	{Front: "I am running a few minutes late.", Back: "Я опаздываю на несколько минут.", Note: "Естественный способ предупредить о небольшом опоздании"},
	{Front: "eventually", Back: "в конце концов, со временем", Note: "Не путать с «возможно» (possibly / maybe)."},
	{Front: "to take something for granted", Back: "принимать что-то как должное", Note: "We often take good health for granted."},
	{Front: "Let’s keep in touch.", Back: "Давай оставаться на связи.", Note: "Подходит и для друзей, и для коллег"},
	{Front: "accurate", Back: "точный, достоверный", Note: "Make sure the numbers in the report are accurate."},
	{Front: "It makes sense to double-check before shipping.", Back: "Имеет смысл перепроверить перед релизом.", Note: "it makes sense — это логично / имеет смысл"},
	{Front: "to catch up on", Back: "наверстать, догнать (дела, новости, сон)", Note: "I spent Sunday morning catching up on my reading."},
	{Front: "That sounds like a plan.", Back: "Отличный план / Договорились.", Note: "Разговорное согласие с предложением"},
}

var (
	unsafeFilenameRe = regexp.MustCompile(`[\\/:*?"<>|\r\n]+`)
	multiSpaceRe     = regexp.MustCompile(`\s+`)
	nonASCIIRe       = regexp.MustCompile(`[^\x20-\x7E]+`)
)

func sanitizeDownloadFilename(name string) string {
	cleaned := unsafeFilenameRe.ReplaceAllString(name, " ")
	cleaned = strings.TrimSpace(multiSpaceRe.ReplaceAllString(cleaned, "-"))
	if cleaned == "" {
		return "wordpicker-deck"
	}
	return cleaned
}

type optionalNullableInt struct {
	Present bool
	Value   *int
}

func (o *optionalNullableInt) UnmarshalJSON(data []byte) error {
	o.Present = true
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "null" || trimmed == `""` {
		o.Value = nil
		return nil
	}
	var v int
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	if v < 0 {
		o.Value = nil
		return nil
	}
	o.Value = &v
	return nil
}

func (s *Server) handleListDecks(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	decks, err := listDeckSummaries(s.db, user.ID, fsrs.FormatISO(time.Now().UTC()))
	if err != nil {
		log.Printf("[WordPicker] listDecks error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"decks": decks})
}

func (s *Server) handleCreateDeck(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	name := strings.TrimSpace(body.Name)
	description := strings.TrimSpace(body.Description)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Укажите название колоды")
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		writeError(w, http.StatusBadRequest, "Название колоды не должно превышать 120 символов")
		return
	}
	if utf8.RuneCountInString(description) > 500 {
		writeError(w, http.StatusBadRequest, "Описание колоды не должно превышать 500 символов")
		return
	}

	nowIso := fsrs.FormatISO(time.Now().UTC())
	res, err := s.db.Exec(
		`INSERT INTO decks (user_id, name, description, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?)`,
		user.ID, name, description, nowIso, nowIso,
	)
	if err != nil {
		log.Printf("[WordPicker] createDeck error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	deckID, _ := res.LastInsertId()
	deck, err := getDeckSummary(s.db, deckID, user.ID, nowIso)
	if err != nil {
		log.Printf("[WordPicker] getDeckSummary error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"deck": deck})
}

func (s *Server) handleCreateSampleDeck(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	nowIso := fsrs.FormatISO(time.Now().UTC())

	deckID, err := db.WithTx(s.db, func(tx *sql.Tx) (int64, error) {
		res, err := tx.Exec(
			`INSERT INTO decks (user_id, name, description, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?)`,
			user.ID, sampleDeckName, sampleDeckDescription, nowIso, nowIso,
		)
		if err != nil {
			return 0, err
		}
		newDeckID, err := res.LastInsertId()
		if err != nil {
			return 0, err
		}

		stmt, err := tx.Prepare(
			`INSERT INTO cards (deck_id, user_id, front, back, note, state, stability, difficulty, reps, lapses, due_at, last_review_at, created_at)
			 VALUES (?, ?, ?, ?, ?, 'new', 0, 0, 0, 0, ?, NULL, ?)`,
		)
		if err != nil {
			return 0, err
		}
		defer stmt.Close()

		for _, card := range sampleCards {
			if _, err := stmt.Exec(newDeckID, user.ID, card.Front, card.Back, card.Note, nowIso, nowIso); err != nil {
				return 0, err
			}
		}
		return newDeckID, nil
	})
	if err != nil {
		log.Printf("[WordPicker] createSampleDeck error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	deck, err := getDeckSummary(s.db, deckID, user.ID, nowIso)
	if err != nil {
		log.Printf("[WordPicker] getDeckSummary error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"deck": deck})
}

func (s *Server) handleUpdateDeck(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	deckID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор колоды")
		return
	}

	var existingName, existingDesc string
	err := s.db.QueryRow(
		`SELECT name, description FROM decks WHERE id = ? AND user_id = ?`,
		deckID, user.ID,
	).Scan(&existingName, &existingDesc)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Колода не найдена")
		return
	}
	if err != nil {
		log.Printf("[WordPicker] updateDeck lookup error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	nextName := existingName
	if body.Name != nil {
		nextName = strings.TrimSpace(*body.Name)
	}
	nextDesc := existingDesc
	if body.Description != nil {
		nextDesc = strings.TrimSpace(*body.Description)
	}

	if nextName == "" {
		writeError(w, http.StatusBadRequest, "Название колоды не может быть пустым")
		return
	}
	if utf8.RuneCountInString(nextName) > 120 {
		writeError(w, http.StatusBadRequest, "Название колоды не должно превышать 120 символов")
		return
	}
	if utf8.RuneCountInString(nextDesc) > 500 {
		writeError(w, http.StatusBadRequest, "Описание колоды не должно превышать 500 символов")
		return
	}

	nowIso := fsrs.FormatISO(time.Now().UTC())
	if _, err := s.db.Exec(
		`UPDATE decks SET name = ?, description = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		nextName, nextDesc, nowIso, deckID, user.ID,
	); err != nil {
		log.Printf("[WordPicker] updateDeck exec error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	deck, err := getDeckSummary(s.db, deckID, user.ID, nowIso)
	if err != nil {
		log.Printf("[WordPicker] getDeckSummary error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deck": deck})
}

func (s *Server) handleDeleteDeck(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	deckID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор колоды")
		return
	}

	res, err := s.db.Exec(`DELETE FROM decks WHERE id = ? AND user_id = ?`, deckID, user.ID)
	if err != nil {
		log.Printf("[WordPicker] deleteDeck error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Колода не найдена")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePreviewCsv(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CsvText   string `json:"csvText"`
		Delimiter string `json:"delimiter"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	if strings.TrimSpace(body.CsvText) == "" {
		writeError(w, http.StatusBadRequest, "CSV-файл пуст")
		return
	}

	explicitDelimiter := ""
	if body.Delimiter != "" && body.Delimiter != "auto" {
		if !csvutil.IsValidDelimiter(body.Delimiter) {
			writeError(w, http.StatusBadRequest, "Поддерживаются только разделители: запятая, точка с запятой или табуляция")
			return
		}
		explicitDelimiter = body.Delimiter
	}

	preview := csvutil.Preview(body.CsvText, explicitDelimiter)
	writeJSON(w, http.StatusOK, preview)
}

func (s *Server) handleImportCsv(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	deckID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор колоды")
		return
	}

	var existingID int64
	err := s.db.QueryRow(`SELECT id FROM decks WHERE id = ? AND user_id = ?`, deckID, user.ID).Scan(&existingID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Колода не найдена")
		return
	}
	if err != nil {
		log.Printf("[WordPicker] importCsv deck check error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	var body struct {
		CsvText        string              `json:"csvText"`
		Delimiter      string              `json:"delimiter"`
		HasHeader      *bool               `json:"hasHeader"`
		FrontCol       *int                `json:"frontCol"`
		BackCol        *int                `json:"backCol"`
		NoteCol        optionalNullableInt `json:"noteCol"`
		SkipDuplicates *bool               `json:"skipDuplicates"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	if strings.TrimSpace(body.CsvText) == "" {
		writeError(w, http.StatusBadRequest, "CSV-файл пуст")
		return
	}

	delimiter := ""
	if body.Delimiter != "" && body.Delimiter != "auto" {
		if !csvutil.IsValidDelimiter(body.Delimiter) {
			writeError(w, http.StatusBadRequest, "Некорректный разделитель CSV")
			return
		}
		delimiter = body.Delimiter
	} else {
		delimiter = csvutil.DetectDelimiter(body.CsvText)
	}

	rows := csvutil.Parse(body.CsvText, delimiter, 0)
	if len(rows) == 0 {
		writeError(w, http.StatusBadRequest, "В CSV не найдено ни одной строки с данными")
		return
	}

	autoHasHeader, autoMapping := csvutil.DetectHeaderAndMapping(rows)
	hasHeader := autoHasHeader
	if body.HasHeader != nil {
		hasHeader = *body.HasHeader
	}

	frontCol := autoMapping.FrontCol
	if body.FrontCol != nil && *body.FrontCol >= 0 {
		frontCol = *body.FrontCol
	}
	backCol := autoMapping.BackCol
	if body.BackCol != nil && *body.BackCol >= 0 {
		backCol = *body.BackCol
	}
	noteCol := autoMapping.NoteCol
	if body.NoteCol.Present {
		noteCol = body.NoteCol.Value
	}

	if frontCol == backCol {
		writeError(w, http.StatusBadRequest, "Колонки для лицевой и обратной стороны должны различаться")
		return
	}

	skipDuplicates := true
	if body.SkipDuplicates != nil {
		skipDuplicates = *body.SkipDuplicates
	}

	startIndex := 0
	if hasHeader {
		startIndex = 1
	}
	var dataRows [][]string
	if startIndex < len(rows) {
		dataRows = rows[startIndex:]
	}
	nowIso := fsrs.FormatISO(time.Now().UTC())

	outcome, err := db.WithTx(s.db, func(tx *sql.Tx) (CsvImportResponse, error) {
		resp := CsvImportResponse{
			Errors:    make([]string, 0),
			TotalRows: len(dataRows),
		}

		existingKeys := make(map[string]struct{})
		if skipDuplicates {
			existingRows, err := tx.Query(`SELECT front, back FROM cards WHERE deck_id = ? AND user_id = ?`, deckID, user.ID)
			if err != nil {
				return resp, err
			}
			for existingRows.Next() {
				var f, b string
				if err := existingRows.Scan(&f, &b); err != nil {
					existingRows.Close()
					return resp, err
				}
				key := strings.ToLower(strings.TrimSpace(f)) + "\x00" + strings.ToLower(strings.TrimSpace(b))
				existingKeys[key] = struct{}{}
			}
			if err := existingRows.Close(); err != nil {
				return resp, err
			}
		}

		stmt, err := tx.Prepare(
			`INSERT INTO cards (deck_id, user_id, front, back, note, state, stability, difficulty, reps, lapses, due_at, last_review_at, created_at)
			 VALUES (?, ?, ?, ?, ?, 'new', 0, 0, 0, 0, ?, NULL, ?)`,
		)
		if err != nil {
			return resp, err
		}
		defer stmt.Close()

		for i, row := range dataRows {
			lineNum := startIndex + i + 1
			var front, back, note string
			if frontCol < len(row) {
				front = strings.TrimSpace(row[frontCol])
			}
			if backCol < len(row) {
				back = strings.TrimSpace(row[backCol])
			}
			if noteCol != nil && *noteCol < len(row) {
				note = strings.TrimSpace(row[*noteCol])
			}

			if front == "" || back == "" {
				if len(resp.Errors) < 25 {
					resp.Errors = append(resp.Errors, fmt.Sprintf("Строка %d: отсутствует лицевая или обратная сторона", lineNum))
				}
				continue
			}

			if utf8.RuneCountInString(front) > 2000 || utf8.RuneCountInString(back) > 2000 || utf8.RuneCountInString(note) > 2000 {
				if len(resp.Errors) < 25 {
					resp.Errors = append(resp.Errors, fmt.Sprintf("Строка %d: текст превышает 2000 символов", lineNum))
				}
				continue
			}

			dedupeKey := strings.ToLower(front) + "\x00" + strings.ToLower(back)
			if skipDuplicates {
				if _, dup := existingKeys[dedupeKey]; dup {
					resp.Skipped++
					continue
				}
			}

			if _, err := stmt.Exec(deckID, user.ID, front, back, note, nowIso, nowIso); err != nil {
				return resp, err
			}
			if skipDuplicates {
				existingKeys[dedupeKey] = struct{}{}
			}
			resp.Imported++
		}

		if resp.Imported > 0 {
			if _, err := tx.Exec(`UPDATE decks SET updated_at = ? WHERE id = ? AND user_id = ?`, nowIso, deckID, user.ID); err != nil {
				return resp, err
			}
		}

		return resp, nil
	})
	if err != nil {
		log.Printf("[WordPicker] importCsv tx error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	writeJSON(w, http.StatusOK, outcome)
}

func (s *Server) handleExportCsv(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	deckID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор колоды")
		return
	}

	var deckName string
	err := s.db.QueryRow(`SELECT name FROM decks WHERE id = ? AND user_id = ?`, deckID, user.ID).Scan(&deckName)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Колода не найдена")
		return
	}
	if err != nil {
		log.Printf("[WordPicker] exportCsv deck lookup error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	rows, err := s.db.Query(
		`SELECT front, back, note FROM cards WHERE deck_id = ? AND user_id = ? ORDER BY id ASC`,
		deckID, user.ID,
	)
	if err != nil {
		log.Printf("[WordPicker] exportCsv cards query error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	defer rows.Close()

	exportRows := make([]csvutil.ExportRow, 0)
	for rows.Next() {
		var er csvutil.ExportRow
		if err := rows.Scan(&er.Front, &er.Back, &er.Note); err != nil {
			log.Printf("[WordPicker] exportCsv scan error: %v", err)
			writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
			return
		}
		exportRows = append(exportRows, er)
	}

	csvText := csvutil.Generate(exportRows)
	safeName := sanitizeDownloadFilename(deckName)
	asciiFallback := nonASCIIRe.ReplaceAllString(safeName, "")
	if asciiFallback == "" {
		asciiFallback = fmt.Sprintf("deck-%d", deckID)
	}
	encodedFilename := url.PathEscape(safeName + ".csv")

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.csv"; filename*=UTF-8''%s`, asciiFallback, encodedFilename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(csvText))
}

package api

import (
	"database/sql"
	"errors"
	"log"
	"math"
	"net/http"
	"time"

	"wordpicker/server/internal/db"
	"wordpicker/server/internal/fsrs"
)

const learnAheadWindow = 15 * time.Minute

func toLocalDayKey(t time.Time) string {
	local := t.Local()
	return local.Format("2006-01-02")
}

func computeStreakDays(reviewedAtIsoList []string, now time.Time) int {
	if len(reviewedAtIsoList) == 0 {
		return 0
	}

	activeDays := make(map[string]struct{})
	for _, iso := range reviewedAtIsoList {
		if parsed, err := fsrs.ParseISO(iso); err == nil {
			activeDays[toLocalDayKey(parsed)] = struct{}{}
		}
	}

	nowLocal := now.Local()
	cursor := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 12, 0, 0, 0, nowLocal.Location())
	if _, ok := activeDays[cursor.Format("2006-01-02")]; !ok {
		cursor = cursor.AddDate(0, 0, -1)
		if _, ok := activeDays[cursor.Format("2006-01-02")]; !ok {
			return 0
		}
	}

	streak := 0
	for {
		if _, ok := activeDays[cursor.Format("2006-01-02")]; !ok {
			break
		}
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return streak
}

func (s *Server) queryNextStudyCard(deckID, userID int64, nowIso, learnAheadIso string) (*CardItem, error) {
	queries := []struct {
		sql  string
		args []any
	}{
		{
			// Priority 1: Due learning/relearning cards
			sql: `SELECT ` + cardSelectCols + `
			      FROM cards
			      WHERE deck_id = ? AND user_id = ? AND state IN ('learning', 'relearning') AND due_at <= ?
			      ORDER BY due_at ASC, id ASC
			      LIMIT 1`,
			args: []any{deckID, userID, nowIso},
		},
		{
			// Priority 2: Due review cards
			sql: `SELECT ` + cardSelectCols + `
			      FROM cards
			      WHERE deck_id = ? AND user_id = ? AND state = 'review' AND due_at <= ?
			      ORDER BY due_at ASC, id ASC
			      LIMIT 1`,
			args: []any{deckID, userID, nowIso},
		},
		{
			// Priority 3: New cards
			sql: `SELECT ` + cardSelectCols + `
			      FROM cards
			      WHERE deck_id = ? AND user_id = ? AND state = 'new'
			      ORDER BY id ASC
			      LIMIT 1`,
			args: []any{deckID, userID},
		},
		{
			// Priority 4: Learn-ahead learning/relearning cards due within 15 minutes
			sql: `SELECT ` + cardSelectCols + `
			      FROM cards
			      WHERE deck_id = ? AND user_id = ? AND state IN ('learning', 'relearning') AND due_at <= ?
			      ORDER BY due_at ASC, id ASC
			      LIMIT 1`,
			args: []any{deckID, userID, learnAheadIso},
		},
	}

	for _, q := range queries {
		card, _, err := scanCardItem(s.db.QueryRow(q.sql, q.args...))
		if err == nil {
			return &card, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	return nil, nil
}

func (s *Server) handleStudyQueue(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	deckID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор колоды")
		return
	}

	now := time.Now().UTC()
	nowIso := fsrs.FormatISO(now)
	learnAheadIso := fsrs.FormatISO(now.Add(learnAheadWindow))

	deck, err := getDeckSummary(s.db, deckID, user.ID, nowIso)
	if err != nil {
		log.Printf("[WordPicker] study deck summary error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	if deck == nil {
		writeError(w, http.StatusNotFound, "Колода не найдена")
		return
	}

	nextCard, err := s.queryNextStudyCard(deckID, user.ID, nowIso, learnAheadIso)
	if err != nil {
		log.Printf("[WordPicker] study queue query error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	var nextDueNull sql.NullString
	_ = s.db.QueryRow(
		`SELECT MIN(due_at)
		 FROM cards
		 WHERE deck_id = ? AND user_id = ? AND state != 'new' AND due_at > ?`,
		deckID, user.ID, nowIso,
	).Scan(&nextDueNull)

	var nextDueAt *string
	if nextDueNull.Valid {
		v := nextDueNull.String
		nextDueAt = &v
	}

	var studyCard *StudyCard
	if nextCard != nil {
		snap := fsrs.CardSnapshot{
			State:        nextCard.State,
			Stability:    nextCard.Stability,
			Difficulty:   nextCard.Difficulty,
			Reps:         nextCard.Reps,
			Lapses:       nextCard.Lapses,
			LastReviewAt: nextCard.LastReviewAt,
		}
		var cardRetrievability *float64
		if nextCard.State == fsrs.StateReview && nextCard.Stability > 0 {
			rVal := fsrs.Retrievability(fsrs.ComputeElapsedDays(nextCard.LastReviewAt, now), nextCard.Stability)
			cardRetrievability = &rVal
		}
		studyCard = &StudyCard{
			CardItem:       *nextCard,
			Retrievability: cardRetrievability,
			Previews:       fsrs.PreviewRatings(snap, now),
		}
	}

	payload := StudyResponse{
		Deck: *deck,
		Card: studyCard,
		Remaining: StudyRemaining{
			NewCount:      deck.NewCount,
			LearningCount: deck.LearningCount,
			ReviewCount:   deck.ReviewDueCount,
			Total:         deck.NewCount + deck.LearningCount + deck.ReviewDueCount,
		},
		NextDueAt: nextDueAt,
	}

	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleReviewCard(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	cardID, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор карточки")
		return
	}

	var body struct {
		Rating     int      `json:"rating"`
		DurationMs *float64 `json:"durationMs"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	if body.Rating != 1 && body.Rating != 2 && body.Rating != 3 {
		writeError(w, http.StatusBadRequest, "Оценка должна быть 1, 2 или 3")
		return
	}
	rating := fsrs.Rating(body.Rating)

	var durationMs sql.NullInt64
	if body.DurationMs != nil && !math.IsNaN(*body.DurationMs) && !math.IsInf(*body.DurationMs, 0) && *body.DurationMs >= 0 {
		clamped := math.Min(3600000, math.Round(*body.DurationMs))
		durationMs = sql.NullInt64{Int64: int64(clamped), Valid: true}
	}

	now := time.Now().UTC()
	nowIso := fsrs.FormatISO(now)

	var errCardNotFound = errors.New("card not found")

	outcome, err := db.WithTx(s.db, func(tx *sql.Tx) (ReviewResponse, error) {
		var zero ReviewResponse
		existing, _, err := scanCardItem(
			tx.QueryRow(`SELECT `+cardSelectCols+` FROM cards WHERE id = ? AND user_id = ?`, cardID, user.ID),
		)
		if errors.Is(err, sql.ErrNoRows) {
			return zero, errCardNotFound
		}
		if err != nil {
			return zero, err
		}

		snap := fsrs.CardSnapshot{
			State:        existing.State,
			Stability:    existing.Stability,
			Difficulty:   existing.Difficulty,
			Reps:         existing.Reps,
			Lapses:       existing.Lapses,
			LastReviewAt: existing.LastReviewAt,
		}
		result := fsrs.ReviewCard(snap, rating, now)

		if _, err := tx.Exec(
			`UPDATE cards
			 SET state = ?, stability = ?, difficulty = ?, reps = ?, lapses = ?, due_at = ?, last_review_at = ?
			 WHERE id = ? AND user_id = ?`,
			string(result.State),
			result.Stability,
			result.Difficulty,
			result.Reps,
			result.Lapses,
			result.DueAt,
			result.LastReviewAt,
			cardID,
			user.ID,
		); err != nil {
			return zero, err
		}

		if _, err := tx.Exec(
			`INSERT INTO review_logs (
			   card_id, user_id, deck_id, rating, state_before, state_after,
			   stability_after, difficulty_after, elapsed_days, scheduled_days, duration_ms, reviewed_at
			 )
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			cardID,
			user.ID,
			existing.DeckID,
			int(rating),
			string(existing.State),
			string(result.State),
			result.Stability,
			result.Difficulty,
			result.ElapsedDays,
			result.ScheduledDays,
			durationMs,
			nowIso,
		); err != nil {
			return zero, err
		}

		if _, err := tx.Exec(`UPDATE decks SET updated_at = ? WHERE id = ? AND user_id = ?`, nowIso, existing.DeckID, user.ID); err != nil {
			return zero, err
		}

		updated, _, err := scanCardItem(tx.QueryRow(`SELECT `+cardSelectCols+` FROM cards WHERE id = ?`, cardID))
		if err != nil {
			return zero, err
		}

		return ReviewResponse{
			Card:          updated,
			IntervalLabel: result.IntervalLabel,
			NextDueAt:     result.DueAt,
		}, nil
	})
	if errors.Is(err, errCardNotFound) {
		writeError(w, http.StatusNotFound, "Карточка не найдена")
		return
	}
	if err != nil {
		log.Printf("[WordPicker] reviewCard tx error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	writeJSON(w, http.StatusOK, outcome)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	now := time.Now()
	nowIso := fsrs.FormatISO(now.UTC())
	startOfToday := fsrs.FormatISO(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UTC())

	var reviewedToday, correctToday int
	if err := s.db.QueryRow(
		`SELECT
		   COUNT(*) AS reviewed_today,
		   COALESCE(SUM(CASE WHEN rating >= 2 THEN 1 ELSE 0 END), 0) AS correct_today
		 FROM review_logs
		 WHERE user_id = ? AND reviewed_at >= ?`,
		user.ID, startOfToday,
	).Scan(&reviewedToday, &correctToday); err != nil {
		log.Printf("[WordPicker] stats today query error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	var totalCards, totalDue, masteredCards int
	if err := s.db.QueryRow(
		`SELECT
		   COUNT(*) AS total_cards,
		   COALESCE(SUM(CASE WHEN state = 'new' OR due_at <= ? THEN 1 ELSE 0 END), 0) AS total_due,
		   COALESCE(SUM(CASE WHEN state = 'review' AND stability >= 21 THEN 1 ELSE 0 END), 0) AS mastered_cards
		 FROM cards
		 WHERE user_id = ?`,
		nowIso, user.ID,
	).Scan(&totalCards, &totalDue, &masteredCards); err != nil {
		log.Printf("[WordPicker] stats card agg error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	rows, err := s.db.Query(
		`SELECT reviewed_at FROM review_logs WHERE user_id = ? ORDER BY reviewed_at DESC`,
		user.ID,
	)
	if err != nil {
		log.Printf("[WordPicker] stats review dates error: %v", err)
		writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	defer rows.Close()

	reviewDates := make([]string, 0)
	for rows.Next() {
		var ts string
		if err := rows.Scan(&ts); err == nil {
			reviewDates = append(reviewDates, ts)
		}
	}

	var retentionRateToday *int
	if reviewedToday > 0 {
		pct := int(math.Round((float64(correctToday) / float64(reviewedToday)) * 100))
		retentionRateToday = &pct
	}

	stats := StatsResponse{
		ReviewedToday:      reviewedToday,
		CorrectToday:       correctToday,
		RetentionRateToday: retentionRateToday,
		StreakDays:         computeStreakDays(reviewDates, now),
		TotalCards:         totalCards,
		TotalDue:           totalDue,
		MasteredCards:      masteredCards,
	}

	writeJSON(w, http.StatusOK, stats)
}

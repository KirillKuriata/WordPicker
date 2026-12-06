package api

import (
	"database/sql"
	"errors"
	"strconv"

	"wordpicker/server/internal/fsrs"
)

const deckSummarySelect = `
SELECT
  d.id,
  d.name,
  d.description,
  d.created_at,
  d.updated_at,
  COUNT(c.id) AS total_cards,
  COALESCE(SUM(CASE WHEN c.state = 'new' OR c.due_at <= ? THEN 1 ELSE 0 END), 0) AS due_count,
  COALESCE(SUM(CASE WHEN c.state = 'new' THEN 1 ELSE 0 END), 0) AS new_count,
  COALESCE(SUM(CASE WHEN c.state IN ('learning', 'relearning') THEN 1 ELSE 0 END), 0) AS learning_count,
  COALESCE(SUM(CASE WHEN c.state = 'review' AND c.due_at <= ? THEN 1 ELSE 0 END), 0) AS review_due_count,
  COALESCE(SUM(CASE WHEN c.state = 'review' AND c.stability >= 21 THEN 1 ELSE 0 END), 0) AS mastered_count
FROM decks d
LEFT JOIN cards c ON c.deck_id = d.id
`

const cardSelectCols = `id, deck_id, user_id, front, back, note, state, stability, difficulty, reps, lapses, due_at, last_review_at, created_at`

type cardScanner interface {
	Scan(dest ...any) error
}

func scanCardItem(s cardScanner) (CardItem, int64, error) {
	var (
		c            CardItem
		userID       int64
		state        string
		lastReviewAt sql.NullString
	)
	err := s.Scan(
		&c.ID,
		&c.DeckID,
		&userID,
		&c.Front,
		&c.Back,
		&c.Note,
		&state,
		&c.Stability,
		&c.Difficulty,
		&c.Reps,
		&c.Lapses,
		&c.DueAt,
		&lastReviewAt,
		&c.CreatedAt,
	)
	if err != nil {
		return CardItem{}, 0, err
	}
	c.State = fsrs.CardState(state)
	if lastReviewAt.Valid {
		v := lastReviewAt.String
		c.LastReviewAt = &v
	}
	return c, userID, nil
}

func parseIDParam(raw string) (int64, bool) {
	if raw == "" {
		return 0, false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, false
		}
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func listDeckSummaries(database *sql.DB, userID int64, nowIso string) ([]DeckSummary, error) {
	rows, err := database.Query(
		deckSummarySelect+`
		WHERE d.user_id = ?
		GROUP BY d.id
		ORDER BY d.updated_at DESC, d.id DESC`,
		nowIso, nowIso, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	decks := make([]DeckSummary, 0)
	for rows.Next() {
		var d DeckSummary
		if err := rows.Scan(
			&d.ID, &d.Name, &d.Description, &d.CreatedAt, &d.UpdatedAt,
			&d.TotalCards, &d.DueCount, &d.NewCount, &d.LearningCount,
			&d.ReviewDueCount, &d.MasteredCount,
		); err != nil {
			return nil, err
		}
		decks = append(decks, d)
	}
	return decks, rows.Err()
}

func getDeckSummary(database *sql.DB, deckID, userID int64, nowIso string) (*DeckSummary, error) {
	var d DeckSummary
	err := database.QueryRow(
		deckSummarySelect+`
		WHERE d.id = ? AND d.user_id = ?
		GROUP BY d.id`,
		nowIso, nowIso, deckID, userID,
	).Scan(
		&d.ID, &d.Name, &d.Description, &d.CreatedAt, &d.UpdatedAt,
		&d.TotalCards, &d.DueCount, &d.NewCount, &d.LearningCount,
		&d.ReviewDueCount, &d.MasteredCount,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

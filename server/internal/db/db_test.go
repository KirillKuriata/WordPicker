package db

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func TestOpenSchemaForeignKeysAndTransactions(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "nested", "wordpicker.db")
	database, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()

	// Check WAL mode
	var journalMode string
	if err := database.QueryRow(`PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Errorf("expected wal journal mode, got %q", journalMode)
	}

	// Check FK cascade on delete user -> decks -> cards
	now := "2026-01-01T00:00:00.000Z"
	res, err := database.Exec(`INSERT INTO users (email, name, password_hash, created_at) VALUES (?, ?, ?, ?)`, "a@b.com", "A", "hash", now)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	uid, _ := res.LastInsertId()

	res, err = database.Exec(`INSERT INTO decks (user_id, name, description, created_at, updated_at) VALUES (?, ?, '', ?, ?)`, uid, "Deck", now, now)
	if err != nil {
		t.Fatalf("insert deck: %v", err)
	}
	did, _ := res.LastInsertId()

	_, err = database.Exec(`INSERT INTO cards (deck_id, user_id, front, back, due_at, created_at) VALUES (?, ?, 'hi', 'привет', ?, ?)`, did, uid, now, now)
	if err != nil {
		t.Fatalf("insert card: %v", err)
	}

	// Rollback test via WithTx
	_, err = WithTx(database, func(tx *sql.Tx) (int, error) {
		if _, err := tx.Exec(`INSERT INTO decks (user_id, name, description, created_at, updated_at) VALUES (?, 'Temp', '', ?, ?)`, uid, now, now); err != nil {
			return 0, err
		}
		return 0, errors.New("abort tx")
	})
	if err == nil {
		t.Fatalf("expected tx error")
	}

	var deckCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM decks`).Scan(&deckCount); err != nil {
		t.Fatalf("count decks: %v", err)
	}
	if deckCount != 1 {
		t.Errorf("expected 1 deck after rollback, got %d", deckCount)
	}

	// Cascade delete
	if _, err := database.Exec(`DELETE FROM users WHERE id = ?`, uid); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	var cardCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM cards`).Scan(&cardCount); err != nil {
		t.Fatalf("count cards: %v", err)
	}
	if cardCount != 0 {
		t.Errorf("expected 0 cards after cascade delete, got %d", cardCount)
	}
}

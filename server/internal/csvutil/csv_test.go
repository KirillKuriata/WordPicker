package csvutil

import (
	"strings"
	"testing"
)

func TestParseRFC4180BOMQuotesAndMultiline(t *testing.T) {
	raw := "\uFEFFfront,back,note\r\n" +
		"\"Hello, world\",\"Привет, \"\"мир\"\"\",\"Строка 1\nСтрока 2\"\r\n" +
		"\r\n" +
		"resilient,устойчивый,пример\r\n"

	rows := Parse(raw, ",", 0)
	if len(rows) != 3 {
		t.Fatalf("expected 3 non-empty rows, got %d: %+v", len(rows), rows)
	}
	if rows[0][0] != "front" || rows[0][1] != "back" || rows[0][2] != "note" {
		t.Errorf("BOM not stripped or bad header: %+v", rows[0])
	}
	if rows[1][0] != "Hello, world" || rows[1][1] != `Привет, "мир"` || rows[1][2] != "Строка 1\nСтрока 2" {
		t.Errorf("unexpected quoted row: %+v", rows[1])
	}
	if rows[2][0] != "resilient" || rows[2][1] != "устойчивый" {
		t.Errorf("unexpected third row: %+v", rows[2])
	}
}

func TestAutoDetectDelimitersAndCyrillicHeaders(t *testing.T) {
	semi := "Слово;Переклад;Приклад\napple;яблуко;green apple\nbook;книга;good book\n"
	if got := DetectDelimiter(semi); got != ";" {
		t.Errorf("expected semicolon delimiter, got %q", got)
	}

	preview := Preview(semi, "")
	if preview.DetectedDelimiter != ";" {
		t.Errorf("expected detected ';', got %q", preview.DetectedDelimiter)
	}
	if !preview.SuggestedHasHeader {
		t.Errorf("expected Cyrillic headers to be detected")
	}
	if preview.SuggestedMapping.FrontCol != 0 || preview.SuggestedMapping.BackCol != 1 || preview.SuggestedMapping.NoteCol == nil || *preview.SuggestedMapping.NoteCol != 2 {
		t.Errorf("unexpected column mapping: %+v", preview.SuggestedMapping)
	}

	tsv := "cat\tкот\ndog\tсобака\nbird\tптица\n"
	if got := DetectDelimiter(tsv); got != "\t" {
		t.Errorf("expected tab delimiter, got %q", got)
	}
	tsvPreview := Preview(tsv, "")
	if tsvPreview.SuggestedHasHeader {
		t.Errorf("expected headerless TSV to have SuggestedHasHeader=false")
	}
	if tsvPreview.SuggestedMapping.NoteCol != nil {
		t.Errorf("expected nil NoteCol for 2-column TSV, got %v", *tsvPreview.SuggestedMapping.NoteCol)
	}
}

func TestGenerateCsvRoundTrip(t *testing.T) {
	input := []ExportRow{
		{Front: "take it easy", Back: "не переживай, расслабься", Note: `He said "take it easy"`},
		{Front: "line1\nline2", Back: "перенос", Note: ""},
	}
	generated := Generate(input)
	if !strings.HasPrefix(generated, "\uFEFFfront,back,note\r\n") {
		t.Fatalf("generated CSV missing UTF-8 BOM or header: %q", generated[:30])
	}

	parsed := Parse(generated, ",", 0)
	if len(parsed) != 3 {
		t.Fatalf("expected 3 rows after round-trip, got %d", len(parsed))
	}
	if parsed[1][0] != input[0].Front || parsed[1][1] != input[0].Back || parsed[1][2] != input[0].Note {
		t.Errorf("row 1 mismatch: got %+v, want %+v", parsed[1], input[0])
	}
	if parsed[2][0] != input[1].Front || parsed[2][1] != input[1].Back || parsed[2][2] != input[1].Note {
		t.Errorf("row 2 mismatch: got %+v, want %+v", parsed[2], input[1])
	}
}

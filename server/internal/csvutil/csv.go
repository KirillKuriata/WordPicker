package csvutil

import (
	"math"
	"regexp"
	"strings"
	"unicode/utf8"
)

type ColumnMapping struct {
	FrontCol int  `json:"frontCol"`
	BackCol  int  `json:"backCol"`
	NoteCol  *int `json:"noteCol"`
}

type PreviewResult struct {
	DetectedDelimiter  string        `json:"detectedDelimiter"`
	Rows               [][]string    `json:"rows"`
	TotalRows          int           `json:"totalRows"`
	SuggestedHasHeader bool          `json:"suggestedHasHeader"`
	SuggestedMapping   ColumnMapping `json:"suggestedMapping"`
}

type ExportRow struct {
	Front string
	Back  string
	Note  string
}

var candidateDelimiters = []string{",", ";", "\t"}

var frontHeaders = map[string]struct{}{
	"front": {}, "word": {}, "term": {}, "question": {}, "phrase": {}, "sentence": {},
	"english": {}, "en": {}, "source": {},
	"слово": {}, "питання": {}, "фраза": {}, "речення": {},
	"лицьова": {}, "оригінал": {}, "термін": {}, "вираз": {}, "вислів": {},
	"вопрос": {}, "предложение": {}, "лицевая": {}, "оригинал": {}, "термин": {}, "выражение": {},
}

var backHeaders = map[string]struct{}{
	"back": {}, "translation": {}, "meaning": {}, "answer": {}, "definition": {},
	"ukrainian": {}, "uk": {}, "ua": {}, "russian": {}, "ru": {}, "target": {},
	"переклад": {}, "відповідь": {}, "значення": {}, "зворотна": {}, "визначення": {},
	"перевод": {}, "ответ": {}, "значение": {}, "обратная": {}, "определение": {},
}

var noteHeaders = map[string]struct{}{
	"note": {}, "notes": {}, "example": {}, "hint": {}, "context": {}, "comment": {},
	"tag": {}, "tags": {}, "transcription": {},
	"приклад": {}, "підказка": {}, "примітка": {}, "нотатка": {}, "коментар": {},
	"контекст": {}, "транскрипція": {},
	"пример": {}, "подсказка": {}, "заметка": {}, "комментарий": {},
	"транскрипция": {}, "примечание": {},
}

var sepNormRegex = regexp.MustCompile(`[\s_-]+`)

func NormalizeInput(raw string) string {
	withoutBOM := strings.TrimPrefix(raw, "\uFEFF")
	withoutCRLF := strings.ReplaceAll(withoutBOM, "\r\n", "\n")
	return strings.ReplaceAll(withoutCRLF, "\r", "\n")
}

func IsValidDelimiter(value string) bool {
	return value == "," || value == ";" || value == "\t"
}

// Parse implements RFC 4180 CSV parsing with quoted commas, escaped "", and multiline fields.
// Pass maxNonEmptyRows <= 0 to parse all rows.
func Parse(rawText string, delimiter string, maxNonEmptyRows int) [][]string {
	if !IsValidDelimiter(delimiter) {
		delimiter = ","
	}
	delimByte := delimiter[0]

	text := NormalizeInput(rawText)
	if len(text) == 0 {
		return [][]string{}
	}

	rows := make([][]string, 0)
	row := make([]string, 0)
	var field strings.Builder
	inQuotes := false
	atFieldStart := true

	pushRowIfNonEmpty := func() bool {
		row = append(row, field.String())
		field.Reset()
		atFieldStart = true

		allEmpty := true
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				allEmpty = false
				break
			}
		}
		if !allEmpty {
			rows = append(rows, row)
		}
		row = make([]string, 0)

		return maxNonEmptyRows > 0 && len(rows) >= maxNonEmptyRows
	}

	for i := 0; i < len(text); i++ {
		ch := text[i]

		if inQuotes {
			if ch == '"' {
				if i+1 < len(text) && text[i+1] == '"' {
					field.WriteByte('"')
					i++
				} else {
					inQuotes = false
				}
			} else {
				field.WriteByte(ch)
			}
			continue
		}

		if atFieldStart && ch == '"' {
			inQuotes = true
			atFieldStart = false
			continue
		}

		if ch == delimByte {
			row = append(row, field.String())
			field.Reset()
			atFieldStart = true
			continue
		}

		if ch == '\n' {
			if pushRowIfNonEmpty() {
				return rows
			}
			continue
		}

		field.WriteByte(ch)
		atFieldStart = false
	}

	if field.Len() > 0 || len(row) > 0 {
		pushRowIfNonEmpty()
	}

	return rows
}

func scoreDelimiter(text, delimiter string) float64 {
	sampleRows := Parse(text, delimiter, 10)
	if len(sampleRows) == 0 {
		return math.Inf(-1)
	}

	multiColRows := 0
	freq := make(map[int]int)
	for _, r := range sampleRows {
		c := len(r)
		if c > 1 {
			multiColRows++
			freq[c]++
		}
	}
	if multiColRows == 0 {
		return -1000
	}

	modalCount := 0
	modalFreq := 0
	for count, f := range freq {
		if f > modalFreq || (f == modalFreq && count > modalCount) {
			modalFreq = f
			modalCount = count
		}
	}

	consistencyRatio := float64(modalFreq) / float64(len(sampleRows))
	multiColRatio := float64(multiColRows) / float64(len(sampleRows))
	colBonus := math.Min(float64(modalCount), 5) * 0.1

	return consistencyRatio*10 + multiColRatio*5 + colBonus
}

func DetectDelimiter(rawText string) string {
	text := NormalizeInput(rawText)
	bestDelimiter := ","
	bestScore := math.Inf(-1)

	for _, candidate := range candidateDelimiters {
		score := scoreDelimiter(text, candidate)
		if score > bestScore {
			bestScore = score
			bestDelimiter = candidate
		}
	}
	return bestDelimiter
}

func normalizeHeaderCell(cell string) string {
	s := strings.ToLower(strings.TrimSpace(cell))
	s = sepNormRegex.ReplaceAllString(s, " ")
	s = strings.Trim(s, `"'`)
	return s
}

func matchesHeaderSet(cell string, set map[string]struct{}) bool {
	normalized := normalizeHeaderCell(cell)
	if normalized == "" || utf8.RuneCountInString(normalized) > 32 {
		return false
	}
	if _, ok := set[normalized]; ok {
		return true
	}
	firstToken := strings.Split(normalized, " ")[0]
	_, ok := set[firstToken]
	return ok
}

func DetectHeaderAndMapping(rows [][]string) (bool, ColumnMapping) {
	if len(rows) == 0 {
		return false, ColumnMapping{FrontCol: 0, BackCol: 1, NoteCol: nil}
	}

	firstRow := rows[0]
	maxCols := 0
	for _, r := range rows {
		if len(r) > maxCols {
			maxCols = len(r)
		}
	}

	var matchedFront *int
	var matchedBack *int
	var matchedNote *int
	matchedCount := 0

	for i, cell := range firstRow {
		idx := i
		if matchedFront == nil && matchesHeaderSet(cell, frontHeaders) {
			matchedFront = &idx
			matchedCount++
		} else if matchedBack == nil && matchesHeaderSet(cell, backHeaders) {
			matchedBack = &idx
			matchedCount++
		} else if matchedNote == nil && matchesHeaderSet(cell, noteHeaders) {
			matchedNote = &idx
			matchedCount++
		}
	}

	suggestedHasHeader := matchedCount >= 1

	frontCol := 0
	if matchedFront != nil {
		frontCol = *matchedFront
	}

	var backCol int
	if matchedBack != nil {
		backCol = *matchedBack
	} else if maxCols > 1 {
		if frontCol == 0 {
			backCol = 1
		} else {
			backCol = 0
		}
	} else {
		backCol = 1
	}

	noteCol := matchedNote
	if noteCol == nil && !suggestedHasHeader && maxCols >= 3 {
		v := 2
		noteCol = &v
	} else if noteCol == nil && suggestedHasHeader && maxCols >= 3 {
		for i := 0; i < maxCols; i++ {
			if i != frontCol && i != backCol {
				v := i
				noteCol = &v
				break
			}
		}
	}

	return suggestedHasHeader, ColumnMapping{
		FrontCol: frontCol,
		BackCol:  backCol,
		NoteCol:  noteCol,
	}
}

func Preview(rawText string, explicitDelimiter string) PreviewResult {
	delimiter := explicitDelimiter
	if !IsValidDelimiter(delimiter) {
		delimiter = DetectDelimiter(rawText)
	}
	allRows := Parse(rawText, delimiter, 0)
	suggestedHasHeader, suggestedMapping := DetectHeaderAndMapping(allRows)

	previewRows := allRows
	if len(previewRows) > 20 {
		previewRows = previewRows[:20]
	}
	if previewRows == nil {
		previewRows = [][]string{}
	}

	return PreviewResult{
		DetectedDelimiter:  delimiter,
		Rows:               previewRows,
		TotalRows:          len(allRows),
		SuggestedHasHeader: suggestedHasHeader,
		SuggestedMapping:   suggestedMapping,
	}
}

func escapeCsvCell(value string) string {
	if !strings.ContainsAny(value, ",\"\n\r") {
		return value
	}
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func Generate(rows []ExportRow) string {
	lines := make([]string, 0, len(rows)+1)
	lines = append(lines, "front,back,note")
	for _, row := range rows {
		line := strings.Join([]string{
			escapeCsvCell(row.Front),
			escapeCsvCell(row.Back),
			escapeCsvCell(row.Note),
		}, ",")
		lines = append(lines, line)
	}
	return "\uFEFF" + strings.Join(lines, "\r\n") + "\r\n"
}

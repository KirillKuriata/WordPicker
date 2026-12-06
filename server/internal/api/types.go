package api

import (
	"wordpicker/server/internal/auth"
	"wordpicker/server/internal/fsrs"
)

type User = auth.User

type DeckSummary struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	TotalCards     int    `json:"totalCards"`
	DueCount       int    `json:"dueCount"`
	NewCount       int    `json:"newCount"`
	LearningCount  int    `json:"learningCount"`
	ReviewDueCount int    `json:"reviewDueCount"`
	MasteredCount  int    `json:"masteredCount"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

type CardItem struct {
	ID           int64          `json:"id"`
	DeckID       int64          `json:"deckId"`
	Front        string         `json:"front"`
	Back         string         `json:"back"`
	Note         string         `json:"note"`
	State        fsrs.CardState `json:"state"`
	Stability    float64        `json:"stability"`
	Difficulty   float64        `json:"difficulty"`
	Reps         int            `json:"reps"`
	Lapses       int            `json:"lapses"`
	DueAt        string         `json:"dueAt"`
	LastReviewAt *string        `json:"lastReviewAt"`
	CreatedAt    string         `json:"createdAt"`
}

type StudyCard struct {
	CardItem
	Previews       map[int]fsrs.RatingPreview `json:"previews"`
	Retrievability *float64                   `json:"retrievability"`
}

type StudyRemaining struct {
	Total         int `json:"total"`
	NewCount      int `json:"newCount"`
	LearningCount int `json:"learningCount"`
	ReviewCount   int `json:"reviewCount"`
}

type StudyResponse struct {
	Deck      DeckSummary    `json:"deck"`
	Card      *StudyCard     `json:"card"`
	Remaining StudyRemaining `json:"remaining"`
	NextDueAt *string        `json:"nextDueAt"`
}

type ReviewResponse struct {
	Card          CardItem `json:"card"`
	IntervalLabel string   `json:"intervalLabel"`
	NextDueAt     string   `json:"nextDueAt"`
}

type StatsResponse struct {
	ReviewedToday      int  `json:"reviewedToday"`
	CorrectToday       int  `json:"correctToday"`
	RetentionRateToday *int `json:"retentionRateToday"`
	StreakDays         int  `json:"streakDays"`
	TotalCards         int  `json:"totalCards"`
	TotalDue           int  `json:"totalDue"`
	MasteredCards      int  `json:"masteredCards"`
}

type CsvImportResponse struct {
	Imported  int      `json:"imported"`
	Skipped   int      `json:"skipped"`
	Errors    []string `json:"errors"`
	TotalRows int      `json:"totalRows"`
}

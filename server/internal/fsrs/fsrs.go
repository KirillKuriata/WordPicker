package fsrs

import (
	"fmt"
	"math"
	"time"
)

// W holds the 19 official FSRS-5 default parameters.
var W = [19]float64{
	0.40255,  // w0: initial stability for Again (1)
	1.18385,  // w1: initial stability for Hard (2)
	3.173,    // w2: initial stability for Good (3)
	15.69105, // w3: initial stability for Easy (4)
	7.1949,   // w4: initial difficulty base
	0.5345,   // w5: initial difficulty slope
	1.4604,   // w6: difficulty delta weight
	0.0046,   // w7: difficulty mean reversion weight
	1.54575,  // w8: stability recall factor
	0.1192,   // w9: stability recall decay
	1.01925,  // w10: stability recall retrievability factor
	1.9395,   // w11: forget stability base
	0.11,     // w12: forget difficulty decay
	0.29605,  // w13: forget stability power
	2.2698,   // w14: forget retrievability factor
	0.2315,   // w15: hard penalty
	2.9898,   // w16: easy bonus
	0.51655,  // w17: short-term stability scale
	0.6621,   // w18: short-term stability offset
}

const (
	RTarget         = 0.9
	Decay           = -0.5
	Factor          = 19.0 / 81.0
	MaxIntervalDays = 36500

	MinuteMs = 60 * 1000
	HourMs   = 60 * MinuteMs
	DayMs    = 24 * HourMs

	ISOLayout = "2006-01-02T15:04:05.000Z"
)

type CardState string

const (
	StateNew        CardState = "new"
	StateLearning   CardState = "learning"
	StateReview     CardState = "review"
	StateRelearning CardState = "relearning"
)

type Rating int

const (
	RatingAgain Rating = 1
	RatingHard  Rating = 2
	RatingGood  Rating = 3
)

type CardSnapshot struct {
	State        CardState
	Stability    float64
	Difficulty   float64
	Reps         int
	Lapses       int
	LastReviewAt *string
}

type ReviewResult struct {
	State         CardState
	Stability     float64
	Difficulty    float64
	Reps          int
	Lapses        int
	DueAt         string
	LastReviewAt  string
	ElapsedDays   float64
	ScheduledDays float64
	IntervalMs    int64
	IntervalLabel string
}

type RatingPreview struct {
	IntervalLabel string    `json:"intervalLabel"`
	NextState     CardState `json:"nextState"`
	IntervalMs    int64     `json:"intervalMs"`
}

func FormatISO(t time.Time) string {
	return t.UTC().Format(ISOLayout)
}

func ParseISO(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, raw)
}

func Clamp(value, minVal, maxVal float64) float64 {
	return math.Min(maxVal, math.Max(minVal, value))
}

func Retrievability(elapsedDays, stability float64) float64 {
	if stability <= 0 {
		return 0
	}
	t := math.Max(0, elapsedDays)
	return math.Pow(1+(Factor*t)/stability, Decay)
}

func RawIntervalDays(stability float64) float64 {
	if stability <= 0 {
		return 1
	}
	return (stability / Factor) * (math.Pow(RTarget, 1.0/Decay) - 1)
}

func NextIntervalDays(stability float64) int {
	days := math.Round(RawIntervalDays(stability))
	return int(Clamp(days, 1, MaxIntervalDays))
}

func InitialDifficulty(rating int) float64 {
	return Clamp(W[4]-math.Exp(W[5]*float64(rating-1))+1, 1, 10)
}

func NextDifficulty(currentD float64, rating Rating) float64 {
	deltaD := -W[6] * float64(int(rating)-3)
	dPrime := currentD + deltaD*((10-currentD)/9)
	meanReverted := W[7]*InitialDifficulty(4) + (1-W[7])*dPrime
	return Clamp(meanReverted, 1, 10)
}

func ShortTermStability(stability float64, rating Rating) float64 {
	baseS := math.Max(0.1, stability)
	updated := baseS * math.Exp(W[17]*(float64(int(rating)-3)+W[18]))
	return Clamp(updated, 0.1, MaxIntervalDays)
}

func RecallStability(difficulty, stability, currentRetrievability float64, rating Rating) float64 {
	baseS := math.Max(0.1, stability)
	hardPenalty := 1.0
	if rating == RatingHard {
		hardPenalty = W[15]
	}
	growth := math.Exp(W[8]) *
		(11 - difficulty) *
		math.Pow(baseS, -W[9]) *
		(math.Exp(W[10]*(1-currentRetrievability)) - 1) *
		hardPenalty
	return Clamp(baseS*(1+growth), 0.1, MaxIntervalDays)
}

func ForgetStability(difficulty, stability, currentRetrievability float64) float64 {
	baseS := math.Max(0.1, stability)
	postLapse := W[11] *
		math.Pow(difficulty, -W[12]) *
		(math.Pow(baseS+1, W[13]) - 1) *
		math.Exp(W[14]*(1-currentRetrievability))
	return math.Min(baseS, Clamp(postLapse, 0.1, MaxIntervalDays))
}

func formatDecimalUk(value float64) string {
	rounded := math.Round(value*10) / 10
	if rounded == math.Trunc(rounded) {
		return fmt.Sprintf("%.0f", rounded)
	}
	return fmt.Sprintf("%.1f", rounded)
}

func FormatIntervalUk(ms int64) string {
	safeMs := ms
	if safeMs < MinuteMs {
		safeMs = MinuteMs
	}
	if safeMs < HourMs {
		minutes := int(math.Max(1, math.Round(float64(safeMs)/float64(MinuteMs))))
		return fmt.Sprintf("%d хв", minutes)
	}
	if safeMs < DayMs {
		hours := int(math.Max(1, math.Round(float64(safeMs)/float64(HourMs))))
		return fmt.Sprintf("%d год", hours)
	}
	days := float64(safeMs) / float64(DayMs)
	if days < 30 {
		return fmt.Sprintf("%d дн", int(math.Max(1, math.Round(days))))
	}
	if days < 365 {
		months := days / 30
		if months >= 10 {
			return fmt.Sprintf("%d міс", int(math.Round(months)))
		}
		return fmt.Sprintf("%s міс", formatDecimalUk(months))
	}
	years := days / 365
	return fmt.Sprintf("%s р", formatDecimalUk(years))
}

func ComputeElapsedDays(lastReviewAt *string, now time.Time) float64 {
	if lastReviewAt == nil || *lastReviewAt == "" {
		return 0
	}
	lastTime, err := ParseISO(*lastReviewAt)
	if err != nil {
		return 0
	}
	elapsedMs := float64(now.Sub(lastTime).Milliseconds())
	if elapsedMs <= 0 {
		return 0
	}
	return elapsedMs / float64(DayMs)
}

func ReviewCard(card CardSnapshot, rating Rating, now time.Time) ReviewResult {
	nowUTC := now.UTC()
	nowIso := FormatISO(nowUTC)
	elapsedDays := ComputeElapsedDays(card.LastReviewAt, nowUTC)
	nextReps := card.Reps + 1
	nextLapses := card.Lapses

	var (
		nextState     CardState
		nextStability float64
		nextDiff      float64
		intervalMs    int64
		scheduledDays float64
	)

	switch card.State {
	case StateNew:
		nextDiff = InitialDifficulty(int(rating))
		switch rating {
		case RatingAgain:
			nextStability = W[0]
			nextState = StateLearning
			intervalMs = 1 * MinuteMs
			scheduledDays = float64(intervalMs) / float64(DayMs)
		case RatingHard:
			nextStability = W[1]
			nextState = StateLearning
			intervalMs = 10 * MinuteMs
			scheduledDays = float64(intervalMs) / float64(DayMs)
		default:
			nextStability = W[2]
			nextState = StateReview
			days := NextIntervalDays(nextStability)
			intervalMs = int64(days) * DayMs
			scheduledDays = float64(days)
		}

	case StateLearning, StateRelearning:
		currentS := card.Stability
		if currentS <= 0 {
			currentS = W[0]
		}
		currentD := card.Difficulty
		if currentD <= 0 {
			currentD = InitialDifficulty(3)
		}
		nextDiff = NextDifficulty(currentD, rating)
		nextStability = ShortTermStability(currentS, rating)

		switch rating {
		case RatingAgain:
			nextState = card.State
			if card.State == StateRelearning {
				intervalMs = 5 * MinuteMs
			} else {
				intervalMs = 1 * MinuteMs
			}
			scheduledDays = float64(intervalMs) / float64(DayMs)
		case RatingHard:
			nextState = card.State
			intervalMs = 10 * MinuteMs
			scheduledDays = float64(intervalMs) / float64(DayMs)
		default:
			nextState = StateReview
			days := NextIntervalDays(nextStability)
			intervalMs = int64(days) * DayMs
			scheduledDays = float64(days)
		}

	default:
		// StateReview
		currentS := card.Stability
		if currentS <= 0 {
			currentS = W[2]
		}
		currentD := card.Difficulty
		if currentD <= 0 {
			currentD = InitialDifficulty(3)
		}
		currentR := Retrievability(elapsedDays, currentS)
		nextDiff = NextDifficulty(currentD, rating)

		switch rating {
		case RatingAgain:
			nextLapses++
			nextStability = ForgetStability(currentD, currentS, currentR)
			nextState = StateRelearning
			intervalMs = 5 * MinuteMs
			scheduledDays = float64(intervalMs) / float64(DayMs)
		case RatingHard:
			var goodStability float64
			if elapsedDays < 1 {
				nextStability = ShortTermStability(currentS, RatingHard)
				goodStability = ShortTermStability(currentS, RatingGood)
			} else {
				nextStability = RecallStability(currentD, currentS, currentR, RatingHard)
				goodStability = RecallStability(currentD, currentS, currentR, RatingGood)
			}
			goodDays := NextIntervalDays(goodStability)
			hardDays := NextIntervalDays(nextStability)
			if goodDays > 1 && hardDays >= goodDays {
				hardDays = goodDays - 1
				if hardDays < 1 {
					hardDays = 1
				}
			}
			nextState = StateReview
			intervalMs = int64(hardDays) * DayMs
			scheduledDays = float64(hardDays)
		default:
			if elapsedDays < 1 {
				nextStability = ShortTermStability(currentS, RatingGood)
			} else {
				nextStability = RecallStability(currentD, currentS, currentR, RatingGood)
			}
			days := NextIntervalDays(nextStability)
			nextState = StateReview
			intervalMs = int64(days) * DayMs
			scheduledDays = float64(days)
		}
	}

	dueAt := FormatISO(nowUTC.Add(time.Duration(intervalMs) * time.Millisecond))

	return ReviewResult{
		State:         nextState,
		Stability:     nextStability,
		Difficulty:    nextDiff,
		Reps:          nextReps,
		Lapses:        nextLapses,
		DueAt:         dueAt,
		LastReviewAt:  nowIso,
		ElapsedDays:   elapsedDays,
		ScheduledDays: scheduledDays,
		IntervalMs:    intervalMs,
		IntervalLabel: FormatIntervalUk(intervalMs),
	}
}

func PreviewRatings(card CardSnapshot, now time.Time) map[int]RatingPreview {
	r1 := ReviewCard(card, RatingAgain, now)
	r2 := ReviewCard(card, RatingHard, now)
	r3 := ReviewCard(card, RatingGood, now)
	return map[int]RatingPreview{
		1: {
			IntervalLabel: r1.IntervalLabel,
			NextState:     r1.State,
			IntervalMs:    r1.IntervalMs,
		},
		2: {
			IntervalLabel: r2.IntervalLabel,
			NextState:     r2.State,
			IntervalMs:    r2.IntervalMs,
		},
		3: {
			IntervalLabel: r3.IntervalLabel,
			NextState:     r3.State,
			IntervalMs:    r3.IntervalMs,
		},
	}
}

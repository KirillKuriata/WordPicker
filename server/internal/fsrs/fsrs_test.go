package fsrs

import (
	"math"
	"testing"
	"time"
)

func almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestRetrievabilityAndIntervalInversion(t *testing.T) {
	// R(t=S, S) must equal exactly 0.90
	for _, s := range []float64{0.5, 3.173, 14.0, 90.0} {
		r := Retrievability(s, s)
		if !almostEqual(r, RTarget, 1e-9) {
			t.Errorf("Retrievability(%v, %v) = %v, want %v", s, s, r, RTarget)
		}
		raw := RawIntervalDays(s)
		if !almostEqual(raw, s, 1e-9) {
			t.Errorf("RawIntervalDays(%v) = %v, want %v", s, raw, s)
		}
	}

	if r0 := Retrievability(0, 10); !almostEqual(r0, 1.0, 1e-9) {
		t.Errorf("Retrievability(0, 10) = %v, want 1.0", r0)
	}
	if rZero := Retrievability(5, 0); rZero != 0 {
		t.Errorf("Retrievability(5, 0) = %v, want 0", rZero)
	}
}

func TestNewCardRatings123(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	newCard := CardSnapshot{State: StateNew}

	r1 := ReviewCard(newCard, RatingAgain, now)
	r2 := ReviewCard(newCard, RatingHard, now)
	r3 := ReviewCard(newCard, RatingGood, now)

	if r1.State != StateLearning || r1.IntervalLabel != "1 мин" || !almostEqual(r1.Stability, W[0], 1e-9) {
		t.Errorf("unexpected rating 1 result: %+v", r1)
	}
	if r2.State != StateLearning || r2.IntervalLabel != "10 мин" || !almostEqual(r2.Stability, W[1], 1e-9) {
		t.Errorf("unexpected rating 2 result: %+v", r2)
	}
	if r3.State != StateReview || r3.IntervalLabel != "3 дн" || !almostEqual(r3.Stability, W[2], 1e-9) {
		t.Errorf("unexpected rating 3 result: %+v", r3)
	}
	if !(r1.Stability < r2.Stability && r2.Stability < r3.Stability) {
		t.Errorf("expected strictly increasing stability: %v < %v < %v", r1.Stability, r2.Stability, r3.Stability)
	}
	if !(r1.Difficulty > r2.Difficulty && r2.Difficulty > r3.Difficulty) {
		t.Errorf("expected strictly decreasing difficulty from Again to Good: %v > %v > %v", r1.Difficulty, r2.Difficulty, r3.Difficulty)
	}
}

func TestReviewRecallHardVsGoodAndLapse(t *testing.T) {
	baseTime := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	lastReview := FormatISO(baseTime)
	reviewTime := baseTime.Add(10 * 24 * time.Hour)

	card := CardSnapshot{
		State:        StateReview,
		Stability:    10.0,
		Difficulty:   5.0,
		Reps:         3,
		Lapses:       0,
		LastReviewAt: &lastReview,
	}

	resGood := ReviewCard(card, RatingGood, reviewTime)
	resHard := ReviewCard(card, RatingHard, reviewTime)
	resAgain := ReviewCard(card, RatingAgain, reviewTime)

	if resGood.State != StateReview || resGood.Stability <= card.Stability {
		t.Errorf("expected Good recall to grow stability: before=%v after=%v", card.Stability, resGood.Stability)
	}
	if resHard.State != StateReview || resHard.ScheduledDays > resGood.ScheduledDays {
		t.Errorf("expected Hard scheduledDays (%v) <= Good scheduledDays (%v)", resHard.ScheduledDays, resGood.ScheduledDays)
	}
	if resAgain.State != StateRelearning || resAgain.Lapses != 1 || resAgain.IntervalLabel != "5 мин" {
		t.Errorf("unexpected lapse result: %+v", resAgain)
	}
	if resAgain.Stability >= card.Stability {
		t.Errorf("expected lapse stability (%v) < previous stability (%v)", resAgain.Stability, card.Stability)
	}
	if resAgain.Difficulty <= card.Difficulty {
		t.Errorf("expected lapse to increase difficulty: before=%v after=%v", card.Difficulty, resAgain.Difficulty)
	}
}

func TestLearningGraduationAndDifficultyClamping(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	last := FormatISO(now.Add(-5 * time.Minute))

	learningCard := CardSnapshot{
		State:        StateLearning,
		Stability:    W[0],
		Difficulty:   InitialDifficulty(1),
		Reps:         1,
		LastReviewAt: &last,
	}
	grad := ReviewCard(learningCard, RatingGood, now)
	if grad.State != StateReview || grad.ScheduledDays < 1 {
		t.Errorf("expected learning card rated Good to graduate to review: %+v", grad)
	}

	// Repeated Again/Good should stay clamped within [1, 10]
	d := 5.0
	for i := 0; i < 50; i++ {
		d = NextDifficulty(d, RatingAgain)
		if d < 1 || d > 10 {
			t.Fatalf("difficulty out of bounds on Again: %v", d)
		}
	}
	for i := 0; i < 50; i++ {
		d = NextDifficulty(d, RatingGood)
		if d < 1 || d > 10 {
			t.Fatalf("difficulty out of bounds on Good: %v", d)
		}
	}
}

func TestFormatIntervalRuAndPreviewRatings(t *testing.T) {
	cases := []struct {
		ms   int64
		want string
	}{
		{30 * 1000, "1 мин"},
		{5 * MinuteMs, "5 мин"},
		{4 * HourMs, "4 ч"},
		{3 * DayMs, "3 дн"},
		{45 * DayMs, "1.5 мес"},
		{330 * DayMs, "11 мес"},
		{400 * DayMs, "1.1 г"},
	}
	for _, tc := range cases {
		if got := FormatIntervalRu(tc.ms); got != tc.want {
			t.Errorf("FormatIntervalRu(%d) = %q, want %q", tc.ms, got, tc.want)
		}
	}

	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	previews := PreviewRatings(CardSnapshot{State: StateNew}, now)
	if previews[1].IntervalLabel != "1 мин" || previews[2].IntervalLabel != "10 мин" || previews[3].IntervalLabel != "3 дн" {
		t.Errorf("unexpected previews: %+v", previews)
	}
}

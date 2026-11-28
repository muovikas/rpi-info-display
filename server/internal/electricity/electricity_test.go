package electricity

import (
	"testing"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/elering"
)

var helsinki = mustLoad("Europe/Helsinki")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func TestSummarize(t *testing.T) {
	midnight := time.Date(2026, 10, 26, 0, 0, 0, 0, helsinki)
	prices := []elering.Price{
		{Start: midnight.Add(-15 * time.Minute), EuroPerMWh: 99}, // yesterday: dropped
		{Start: midnight, EuroPerMWh: 100},
		{Start: midnight.Add(15 * time.Minute), EuroPerMWh: -5},
	}
	now := midnight.Add(10 * time.Hour)

	s := Summarize(prices, 25.5, now, helsinki)

	if s.VATPercent != 25.5 || len(s.Prices) != 2 {
		t.Fatalf("summary = %+v", s)
	}
	first := s.Prices[0]
	if first.Price != 12.55 { // 100 €/MWh = 10 c/kWh, + 25.5 % VAT
		t.Errorf("first price = %v, want 12.55", first.Price)
	}
	if !first.Start.Equal(midnight) || !first.End.Equal(midnight.Add(15*time.Minute)) {
		t.Errorf("first slot = %v – %v", first.Start, first.End)
	}
	if s.Prices[1].Price != -0.5 { // no VAT on a negative price
		t.Errorf("negative price = %v, want -0.5", s.Prices[1].Price)
	}
	if !s.Prices[1].End.Equal(midnight.Add(30 * time.Minute)) {
		t.Errorf("last slot should end 15 min after its start, got %v", s.Prices[1].End)
	}
}

func TestStartOfDayAcrossDSTChange(t *testing.T) {
	// 25 Oct 2026: clocks go back at 04:00, so the day has 25 hours.
	afternoon := time.Date(2026, 10, 25, 15, 0, 0, 0, helsinki)
	got := startOfDay(afternoon, helsinki)
	want := time.Date(2026, 10, 24, 21, 0, 0, 0, time.UTC) // 00:00 summer time (UTC+3)
	if !got.Equal(want) {
		t.Errorf("startOfDay = %v, want %v", got.UTC(), want)
	}
}

func TestSummarizeEmpty(t *testing.T) {
	if s := Summarize(nil, 25.5, time.Now(), helsinki); s.Prices == nil {
		t.Error("prices must be [] in JSON, not null")
	}
}

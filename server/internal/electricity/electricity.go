// Package electricity prepares spot electricity prices for the display:
// today and tomorrow (when published, around 14:00 Finnish time), in
// cents per kWh including VAT.
package electricity

import (
	"context"
	"math"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/elering"
)

// Fetch gets the prices for today and tomorrow (calendar days in loc).
func Fetch(ctx context.Context, client *elering.Client, now time.Time, loc *time.Location) ([]elering.Price, error) {
	today := startOfDay(now, loc)
	return client.Prices(ctx, today, today.AddDate(0, 0, 2).Add(-time.Millisecond))
}

// Summary is the JSON for GET /api/electricity. Mirrored in web/src/api/types.ts.
type Summary struct {
	VATPercent float64 `json:"vatPercent"`
	Prices     []Price `json:"prices"`
}

// Price of one time slot (15 minutes) in c/kWh including VAT.
type Price struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Price float64   `json:"price"`
}

// Summarize converts the prices from today onwards. VAT is not added to
// negative prices (you don't pay tax on being paid).
func Summarize(prices []elering.Price, vatPercent float64, now time.Time, loc *time.Location) Summary {
	today := startOfDay(now, loc)
	out := []Price{}
	for i, p := range prices {
		if p.Start.Before(today) {
			continue
		}
		cents := p.EuroPerMWh / 10 // €/MWh -> c/kWh
		if cents > 0 {
			cents *= 1 + vatPercent/100
		}
		cents = math.Round(cents*10000) / 10000 // tidy JSON: 0.1782 instead of 0.17820999999999998
		out = append(out, Price{Start: p.Start, End: slotEnd(prices, i), Price: cents})
	}
	return Summary{VATPercent: vatPercent, Prices: out}
}

// slotEnd is the start of the next slot, or 15 minutes for the last one.
func slotEnd(prices []elering.Price, i int) time.Time {
	if i+1 < len(prices) {
		return prices[i+1].Start
	}
	return prices[i].Start.Add(15 * time.Minute)
}

// startOfDay works across daylight saving changes: midnight is computed in
// local time, not by subtracting hours.
func startOfDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

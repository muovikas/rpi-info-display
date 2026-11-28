// Package aurora reads the geomagnetic activity forecast from NOAA's Space
// Weather Prediction Center (free, no key). Activity is given as the Kp index,
// 0-9 in three-hour steps: the higher, the further south the aurora reaches.
package aurora

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const forecastURL = "https://services.swpc.noaa.gov/products/noaa-planetary-k-index-forecast.json"

// How far south the aurora reaches is only a rule of thumb. Published estimates
// for southern Finland are about Kp 4-5, so:
const (
	possibleKp = 4.0
	likelyKp   = 5.0
)

// Chances of seeing the aurora in Tampere, given a dark and clear sky.
const (
	Unlikely = "unlikely"
	Possible = "possible"
	Likely   = "likely"
)

// Summary is the forecast. Mirrored in web/src/api/types.ts.
type Summary struct {
	Kp    float64 `json:"kp"`    // now
	MaxKp float64 `json:"maxKp"` // highest in the coming 24 hours
	// Chance is one of the constants above, based on MaxKp.
	Chance string `json:"chance"`
}

// Fetch gets the forecast.
func Fetch(ctx context.Context, client *http.Client, now time.Time) (Summary, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, forecastURL, nil)
	if err != nil {
		return Summary{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return Summary{}, fmt.Errorf("aurora: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Summary{}, fmt.Errorf("aurora: HTTP %d", resp.StatusCode)
	}
	return parse(resp.Body, now)
}

// parse reads [{"time_tag":"2026-11-03T18:00:00","kp":1.67,…}, …], times in UTC.
func parse(r io.Reader, now time.Time) (Summary, error) {
	var rows []struct {
		Time string  `json:"time_tag"`
		Kp   float64 `json:"kp"`
	}
	if err := json.NewDecoder(r).Decode(&rows); err != nil {
		return Summary{}, fmt.Errorf("aurora: %w", err)
	}

	var s Summary
	found := false
	end := now.Add(24 * time.Hour)
	for _, row := range rows {
		start, err := time.Parse("2006-01-02T15:04:05", row.Time)
		if err != nil {
			return Summary{}, fmt.Errorf("aurora: %w", err)
		}
		if !start.After(now) && now.Before(start.Add(3*time.Hour)) {
			s.Kp, found = row.Kp, true
		}
		if start.Add(3*time.Hour).After(now) && start.Before(end) && row.Kp > s.MaxKp {
			s.MaxKp = row.Kp
		}
	}
	if !found {
		return Summary{}, fmt.Errorf("aurora: no value for %s in %d rows", now.UTC().Format(time.DateTime), len(rows))
	}
	s.Chance = chance(s.MaxKp)
	return s, nil
}

func chance(kp float64) string {
	switch {
	case kp >= likelyKp:
		return Likely
	case kp >= possibleKp:
		return Possible
	}
	return Unlikely
}

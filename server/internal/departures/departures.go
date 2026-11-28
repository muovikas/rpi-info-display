// Package departures turns the departures of the configured stops into the
// list the page shows: upcoming only, soonest first, each bus once.
package departures

import (
	"slices"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/digitransit"
)

const (
	// A departure stays listed this long after its time (it may be late).
	keepAfter = 30 * time.Second
	// At most this many departures are returned.
	limit = 8
)

// Summary is the JSON for GET /api/departures. Mirrored in web/src/api/types.ts.
type Summary struct {
	Configured bool        `json:"configured"` // false if no Digitransit API key is set
	Departures []Departure `json:"departures"`
}

// Departure is one bus leaving one of the stops.
type Departure struct {
	Stop      string    `json:"stop"`
	StopName  string    `json:"stopName"`
	Line      string    `json:"line"`
	Headsign  string    `json:"headsign"`
	Scheduled time.Time `json:"scheduled"`
	Expected  time.Time `json:"expected"` // real-time estimate, or the scheduled time
	Realtime  bool      `json:"realtime"`
}

// NotConfigured is the answer when no API key is set.
func NotConfigured() Summary {
	return Summary{Configured: false, Departures: []Departure{}}
}

// Upcoming returns the departures after now, sorted by expected time.
// The same bus may pass several of our stops (e.g. two stops a minute
// apart on its route); it is listed once, at the first stop.
func Upcoming(all []digitransit.Departure, now time.Time) Summary {
	sorted := slices.Clone(all)
	slices.SortFunc(sorted, func(a, b digitransit.Departure) int {
		return a.Expected.Compare(b.Expected)
	})

	upcoming := []Departure{}
	seen := map[string]bool{}
	for _, d := range sorted {
		if !d.Expected.After(now.Add(-keepAfter)) || (d.Trip != "" && seen[d.Trip]) {
			continue
		}
		seen[d.Trip] = true
		upcoming = append(upcoming, Departure{
			Stop: d.Stop, StopName: d.StopName, Line: d.Line, Headsign: d.Headsign,
			Scheduled: d.Scheduled, Expected: d.Expected, Realtime: d.Realtime,
		})
		if len(upcoming) == limit {
			break
		}
	}
	return Summary{Configured: true, Departures: upcoming}
}

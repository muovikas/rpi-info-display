package departures

import (
	"fmt"
	"testing"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/digitransit"
)

var now = time.Date(2026, 10, 31, 10, 0, 0, 0, time.UTC)

func dep(stop, line, trip string, minutes float64) digitransit.Departure {
	t := now.Add(time.Duration(minutes * float64(time.Minute)))
	return digitransit.Departure{
		Stop: stop, StopName: "Pysäkki " + stop, Line: line, Headsign: "Hervanta",
		Trip: trip, Scheduled: t, Expected: t, Realtime: true,
	}
}

func TestUpcomingSortsAndDropsPast(t *testing.T) {
	got := Upcoming([]digitransit.Departure{
		dep("1002", "3B", "b1", 12),
		dep("1001", "3A", "a1", 5),
		dep("1001", "3A", "a0", -0.25), // left 15 s ago: kept (may be late)
		dep("1002", "3B", "b0", -2),    // left 2 min ago: dropped
	}, now)

	if !got.Configured {
		t.Error("Configured = false")
	}
	var trips []string
	for _, d := range got.Departures {
		trips = append(trips, d.Line+"@"+d.Expected.Sub(now).String())
	}
	if want := "[3A@-15s 3A@5m0s 3B@12m0s]"; fmt.Sprint(trips) != want {
		t.Errorf("got %v, want %s", trips, want)
	}
}

func TestUpcomingListsEachBusOnce(t *testing.T) {
	// Trip a1 passes Keskustori A, then Keskustori B a minute later.
	got := Upcoming([]digitransit.Departure{
		dep("1002", "3A", "a1", 6),
		dep("1001", "3A", "a1", 5),
		dep("1002", "3B", "", 7), // no trip id: never merged
		dep("1001", "3B", "", 7),
	}, now)

	if len(got.Departures) != 3 {
		t.Fatalf("got %d departures, want 3: %+v", len(got.Departures), got.Departures)
	}
	if first := got.Departures[0]; first.Stop != "1001" {
		t.Errorf("the bus should be listed at its first stop, got %s", first.Stop)
	}
}

func TestUpcomingLimit(t *testing.T) {
	var many []digitransit.Departure
	for i := range 20 {
		many = append(many, dep("1001", "3A", fmt.Sprint(i), float64(i)))
	}
	if n := len(Upcoming(many, now).Departures); n != limit {
		t.Errorf("got %d departures, want %d", n, limit)
	}
}

func TestNotConfigured(t *testing.T) {
	s := NotConfigured()
	if s.Configured || s.Departures == nil {
		t.Errorf("%+v: want configured=false and an empty list (JSON [])", s)
	}
}

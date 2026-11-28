package astro

import (
	"math"
	"testing"
	"time"
)

// Reference values came from outside this code:
//   USNO = US Naval Observatory, aa.usno.navy.mil/api (times to the minute)
//   JPL  = NASA JPL Horizons, ssd.jpl.nasa.gov (positions, the top standard)

var (
	tampere  = Site{Lat: 61.498, Lon: 23.761}
	helsinki = mustLoad("Europe/Helsinki")
)

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func at(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, time.UTC)
}

// checkTime fails if t differs from "HH:MM" on the given offset by over tol.
func checkTime(t *testing.T, name string, got *time.Time, y int, m time.Month, d, hh, mm, offset int, tol time.Duration) {
	t.Helper()
	if got == nil {
		t.Errorf("%s: missing", name)
		return
	}
	want := time.Date(y, m, d, hh-offset, mm, 0, 0, time.UTC)
	if diff := got.Sub(want).Abs(); diff > tol {
		t.Errorf("%s: got %s, want %s (off by %s)", name, got.UTC().Format("15:04"), want.Format("15:04"), diff)
	}
}

// The rise and set of the sun: USNO for Tampere, in winter time (+2).
func TestSunAgainstUSNO(t *testing.T) {
	const tol = 2 * time.Minute

	nov := sunDay(time.Date(2026, 11, 3, 0, 0, 0, 0, helsinki), tampere)
	checkTime(t, "3.11. dawn", nov.Dawn, 2026, 11, 3, 7, 11, 2, tol)
	checkTime(t, "3.11. rise", nov.Rise, 2026, 11, 3, 7, 59, 2, tol)
	checkTime(t, "3.11. noon", &nov.Noon, 2026, 11, 3, 12, 9, 2, tol)
	checkTime(t, "3.11. set", nov.Set, 2026, 11, 3, 16, 17, 2, tol)
	checkTime(t, "3.11. dusk", nov.Dusk, 2026, 11, 3, 17, 5, 2, tol)

	dec := sunDay(time.Date(2026, 12, 21, 0, 0, 0, 0, helsinki), tampere)
	checkTime(t, "21.12. rise", dec.Rise, 2026, 12, 21, 9, 43, 2, tol)
	checkTime(t, "21.12. set", dec.Set, 2026, 12, 21, 15, 3, 2, tol)
	if h := dec.DayLength / 3600; h != 5 {
		t.Errorf("midwinter day length %d h, want 5", h)
	}

	// Midsummer, summer time (+3): the sun rises and sets, but it never gets
	// dark enough to end civil twilight (USNO says the same).
	jun := sunDay(time.Date(2026, 6, 21, 0, 0, 0, 0, helsinki), tampere)
	checkTime(t, "21.6. rise", jun.Rise, 2026, 6, 21, 3, 42, 3, tol)
	checkTime(t, "21.6. set", jun.Set, 2026, 6, 21, 23, 12, 3, tol)
	if jun.Dusk != nil || jun.Dawn != nil {
		t.Errorf("no civil twilight at midsummer: dusk %v dawn %v", jun.Dusk, jun.Dawn)
	}
	if jun.DarkFrom != nil {
		t.Errorf("never fully dark at midsummer: %v", jun.DarkFrom)
	}
}

func TestMoonRiseSetAgainstUSNO(t *testing.T) {
	const tol = 4 * time.Minute

	// 3.11.2026 the moon sets at 15:06 and does not rise at all that day.
	nov := moonDay(time.Date(2026, 11, 3, 0, 0, 0, 0, helsinki), at(2026, 11, 3, 10, 0), tampere)
	checkTime(t, "3.11. moonset", nov.Set, 2026, 11, 3, 15, 6, 2, tol)
	if nov.Rise != nil {
		t.Errorf("3.11. moon should not rise, got %v", nov.Rise)
	}
	dec := moonDay(time.Date(2026, 12, 21, 0, 0, 0, 0, helsinki), at(2026, 12, 21, 10, 0), tampere)
	checkTime(t, "21.12. moonrise", dec.Rise, 2026, 12, 21, 12, 12, 2, tol)
	checkTime(t, "21.12. moonset", dec.Set, 2026, 12, 21, 6, 42, 2, tol)
	jun := moonDay(time.Date(2026, 6, 21, 0, 0, 0, 0, helsinki), at(2026, 6, 21, 10, 0), tampere)
	checkTime(t, "21.6. moonrise", jun.Rise, 2026, 6, 21, 12, 59, 3, tol)
	checkTime(t, "21.6. moonset", jun.Set, 2026, 6, 21, 1, 6, 3, tol)
}

func TestMoonPhaseAgainstUSNO(t *testing.T) {
	const tol = 15 * time.Minute
	from := at(2026, 11, 3, 0, 0)
	if got, want := nextPhase(from, 0), at(2026, 11, 9, 7, 2); got.Sub(want).Abs() > tol {
		t.Errorf("new moon %s, want %s", got, want)
	}
	if got, want := nextPhase(from, 180), at(2026, 11, 24, 14, 53); got.Sub(want).Abs() > tol {
		t.Errorf("full moon %s, want %s", got, want)
	}
	if got, want := nextPhase(at(2026, 12, 10, 0, 0), 180), at(2026, 12, 24, 1, 28); got.Sub(want).Abs() > tol {
		t.Errorf("December full moon %s, want %s", got, want)
	}
	// Illumination at USNO's reference: 33 % on 3.11. at 10 UT or so, waning.
	if got := moonIllumination(at(2026, 11, 3, 10, 0)); math.Abs(got-0.33) > 0.05 {
		t.Errorf("illumination 3.11. = %.2f, want about 0.33", got)
	}
	if a := moonPhaseAngle(at(2026, 11, 3, 10, 0)); a < 180 {
		t.Errorf("3.11. the moon wanes: phase angle %.0f, want over 180", a)
	}
	if got := moonIllumination(at(2026, 12, 21, 10, 0)); math.Abs(got-0.90) > 0.05 {
		t.Errorf("illumination 21.12. = %.2f, want about 0.90", got)
	}
}

// The formula is good to 8 minutes here, so the page shows only the date.
func TestSeasonsAgainstUSNO(t *testing.T) {
	const tol = 9 * time.Minute
	tests := []struct {
		lon  float64
		want time.Time
	}{
		{0, at(2026, 3, 20, 14, 46)},
		{90, at(2026, 6, 21, 8, 24)},
		{180, at(2026, 9, 23, 0, 5)},
		{270, at(2026, 12, 21, 20, 50)},
	}
	for _, tt := range tests {
		if got := seasonTime(2026, tt.lon); got.Sub(tt.want).Abs() > tol {
			t.Errorf("longitude %.0f: %s, want %s", tt.lon, got, tt.want)
		}
	}
}

// Altitude and azimuth in Tampere, from JPL, on two dates months apart.
func TestPositionsAgainstJPL(t *testing.T) {
	const tol = 0.25 // degrees
	nov, mar := at(2026, 11, 3, 21, 0), at(2027, 3, 15, 18, 0)
	planets := []struct {
		name string
		o    elements
		when time.Time
		az   float64
		alt  float64
	}{
		{"Mercury", mercury, nov, 335.292258, -42.977440},
		{"Mercury", mercury, mar, 308.057436, -32.589731},
		{"Venus", venus, nov, 0.449662, -42.033114},
		{"Venus", venus, mar, 318.005898, -38.656396},
		{"Mars", mars, nov, 55.232145, 0.634751},
		{"Mars", mars, mar, 129.591995, 38.066394},
		{"Jupiter", jupiter, nov, 52.489718, -3.188044},
		{"Jupiter", jupiter, mar, 136.291104, 38.808446},
		{"Saturn", saturn, nov, 194.278961, 28.910707},
		{"Saturn", saturn, mar, 273.882461, 2.173814},
	}
	for _, p := range planets {
		alt, az := planetAltAz(p.o, p.when, tampere)
		if math.Abs(alt-p.alt) > tol || angleDiff(az, p.az) > tol {
			t.Errorf("%s %s: alt %.2f az %.2f, JPL alt %.2f az %.2f", p.name, p.when.Format("2.1.2006"), alt, az, p.alt, p.az)
		}
	}
	moons := []struct {
		when    time.Time
		az, alt float64
	}{{nov, 44.268229, -13.584348}, {mar, 212.995019, 52.557976}}
	for _, m := range moons {
		alt, az := MoonAltAz(m.when, tampere)
		if math.Abs(alt-m.alt) > tol || angleDiff(az, m.az) > tol {
			t.Errorf("moon %s: alt %.2f az %.2f, JPL alt %.2f az %.2f", m.when.Format("2.1.2006"), alt, az, m.alt, m.az)
		}
	}
}

func angleDiff(a, b float64) float64 {
	d := math.Abs(rev(a) - rev(b))
	return math.Min(d, 360-d)
}

func TestTonight(t *testing.T) {
	// 3.11.2026: Saturn is well up late in the evening, Venus only in the morning.
	byName := map[string]Planet{}
	for _, p := range tonight(time.Date(2026, 11, 3, 0, 0, 0, 0, helsinki), tampere) {
		byName[p.Name] = p
	}
	if len(byName) != 5 {
		t.Fatalf("got %d planets, want 5", len(byName))
	}
	sat := byName["Saturnus"]
	if !sat.Visible || sat.From == nil || sat.To == nil || sat.BestAt == nil || sat.Alt < minPlanetAlt {
		t.Errorf("Saturn should be visible: %+v", sat)
	}

	// The white nights of midsummer: the sun never goes below civil twilight.
	for _, p := range tonight(time.Date(2026, 6, 21, 0, 0, 0, 0, helsinki), tampere) {
		if p.Visible {
			t.Errorf("%s visible on a midsummer night: %+v", p.Name, p)
		}
	}
}

func TestUpcomingEvents(t *testing.T) {
	events := upcomingEvents(time.Date(2026, 11, 3, 0, 0, 0, 0, helsinki), 6)
	want := []string{"Leonidit", "Geminidit", "Talvipäivänseisaus", "Kvadrantidit", "Kevätpäiväntasaus", "Lyridit"}
	if len(events) != len(want) {
		t.Fatalf("got %d events, want %d", len(events), len(want))
	}
	for i, name := range want {
		if events[i].Name != name {
			t.Errorf("event %d = %s, want %s", i, events[i].Name, name)
		}
	}
	if events[2].Date != "2026-12-21" || events[2].Time != nil {
		t.Errorf("winter solstice, date only: %+v", events[2])
	}
	if events[0].Time != nil {
		t.Errorf("a meteor shower has no exact time: %+v", events[0])
	}

	// An eclipse comes up in its turn, with its time, and the local date counts:
	// 20.12.2029 22:43 UTC is already the 21st in Finland.
	dec := upcomingEvents(time.Date(2029, 12, 20, 0, 0, 0, 0, helsinki), 3)
	found := false
	for _, e := range dec {
		if e.Kind == "eclipse" {
			found = e.Date == "2029-12-21" && e.Time != nil
		}
	}
	if !found {
		t.Errorf("total lunar eclipse missing or on the wrong date: %+v", dec)
	}
}

func TestSummarizeUsesNowOnlyForToday(t *testing.T) {
	now := at(2026, 11, 3, 18, 0)
	date := time.Date(2026, 11, 3, 0, 0, 0, 0, helsinki)
	today := Summarize(date, now, tampere, "Tampere", helsinki)
	if want := moonPhaseAngle(now); today.Moon.PhaseAngle != want {
		t.Errorf("today's phase angle %v, want the value now, %v", today.Moon.PhaseAngle, want)
	}
	other := Summarize(date.AddDate(0, 0, 7), now, tampere, "Tampere", helsinki)
	if want := moonPhaseAngle(date.AddDate(0, 0, 7).Add(12 * time.Hour)); other.Moon.PhaseAngle != want {
		t.Errorf("another day's phase angle %v, want its noon, %v", other.Moon.PhaseAngle, want)
	}
	if today.Date != "2026-11-03" || today.Place != "Tampere" {
		t.Errorf("%+v", today)
	}
}

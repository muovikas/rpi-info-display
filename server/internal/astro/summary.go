package astro

import (
	"slices"
	"time"
)

// Altitudes (degrees) at which things are said to happen.
const (
	// A body "rises" when its upper edge appears. The air bends light by about
	// 0.57 degrees at the horizon, and the sun's and the moon's radius is 0.27.
	riseAlt = -0.833
	// Civil twilight ends here: outdoors needs lamps, the brightest stars show.
	civilAlt = -6.0
	// Astronomical twilight ends here: the sky is fully dark.
	darkAlt = -18.0
	// A planet lower than this is hidden by haze and buildings.
	minPlanetAlt = 10.0

	scanStep = 5 * time.Minute // rise and set: step of the search
)

// Summary is the sky for one day, JSON for GET /api/astronomy. Mirrored in
// web/src/api/types.ts. Finnish names in here are shown as they are.
type Summary struct {
	Date    string   `json:"date"`
	Place   string   `json:"place"`
	Sun     Sun      `json:"sun"`
	Moon    Moon     `json:"moon"`
	Planets []Planet `json:"planets"`
	Events  []Event  `json:"events"`
}

// Sun is the day's sun. A time is null if it doesn't happen on that day,
// like the end of civil twilight on a Finnish summer night.
type Sun struct {
	Rise     *time.Time `json:"rise"`
	Set      *time.Time `json:"set"`
	Noon     time.Time  `json:"noon"`
	NoonAlt  float64    `json:"noonAlt"`
	Dawn     *time.Time `json:"dawn"`     // civil twilight begins
	Dusk     *time.Time `json:"dusk"`     // civil twilight ends
	DarkFrom *time.Time `json:"darkFrom"` // the sky becomes fully dark
	DarkTo   *time.Time `json:"darkTo"`   // the morning's first light
	// DayLength and its change from yesterday, in seconds.
	DayLength       int `json:"dayLength"`
	DayLengthChange int `json:"dayLengthChange"`
}

// Moon is the moon at the time asked and on that day.
type Moon struct {
	// PhaseAngle: 0 new moon, 90 first quarter, 180 full, 270 last quarter.
	PhaseAngle   float64    `json:"phaseAngle"`
	Illumination float64    `json:"illumination"` // lit part, 0..1
	Rise         *time.Time `json:"rise"`
	Set          *time.Time `json:"set"`
	NextNew      time.Time  `json:"nextNew"`
	NextFull     time.Time  `json:"nextFull"`
}

// Planet is one naked-eye planet in the coming night. Visible means that it is
// at least 10 degrees up during the night, with the sky dark enough.
type Planet struct {
	Name    string     `json:"name"`
	Visible bool       `json:"visible"`
	From    *time.Time `json:"from"`
	To      *time.Time `json:"to"`
	BestAt  *time.Time `json:"bestAt"`
	Alt     float64    `json:"alt"` // altitude at its best
	Az      float64    `json:"az"`  // compass direction at its best
}

// Summarize calculates the sky for date (only its year, month and day count)
// in loc. For today, moon values follow now; for another day, its noon.
func Summarize(date time.Time, now time.Time, s Site, place string, loc *time.Location) Summary {
	day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, loc)
	at := day.Add(12 * time.Hour)
	if n := now.In(loc); n.Year() == day.Year() && n.YearDay() == day.YearDay() {
		at = n
	}
	return Summary{
		Date:    day.Format(time.DateOnly),
		Place:   place,
		Sun:     sunDay(day, s),
		Moon:    moonDay(day, at, s),
		Planets: tonight(day, s),
		Events:  upcomingEvents(day, 6),
	}
}

// crossing finds the first time in [from, to) when alt(t) crosses target in
// the given direction, or nil. A coarse scan, then halving to under a second.
func crossing(alt func(time.Time) float64, from, to time.Time, target float64, rising bool) *time.Time {
	before := alt(from) - target
	for t := from; t.Before(to); t = t.Add(scanStep) {
		next := t.Add(scanStep)
		after := alt(next) - target
		if (rising && before < 0 && after >= 0) || (!rising && before >= 0 && after < 0) {
			lo, hi := t, next
			for hi.Sub(lo) > time.Second {
				mid := lo.Add(hi.Sub(lo) / 2)
				if (alt(mid)-target >= 0) == rising {
					hi = mid
				} else {
					lo = mid
				}
			}
			found := hi.UTC().Truncate(time.Second)
			return &found
		}
		before = after
	}
	return nil
}

func sunDay(day time.Time, s Site) Sun {
	next := day.AddDate(0, 0, 1)
	alt := func(t time.Time) float64 { a, _ := SunAltAz(t, s); return a }
	sun := Sun{
		Rise:     crossing(alt, day, next, riseAlt, true),
		Set:      crossing(alt, day, next, riseAlt, false),
		Dawn:     crossing(alt, day, next, civilAlt, true),
		Dusk:     crossing(alt, day, next, civilAlt, false),
		DarkTo:   crossing(alt, day, next, darkAlt, true),
		DarkFrom: crossing(alt, day, next, darkAlt, false),
	}

	// Solar noon: the day's highest point, by narrowing the search.
	lo, hi := day, next
	for hi.Sub(lo) > time.Second {
		third := hi.Sub(lo) / 3
		a, b := lo.Add(third), hi.Add(-third)
		if alt(a) < alt(b) {
			lo = a
		} else {
			hi = b
		}
	}
	sun.Noon = lo.UTC().Truncate(time.Second)
	sun.NoonAlt = alt(lo)

	sun.DayLength = dayLength(day, s, sun.Rise, sun.Set)
	prev := day.AddDate(0, 0, -1)
	sun.DayLengthChange = sun.DayLength - dayLength(prev, s,
		crossing(alt, prev, day, riseAlt, true), crossing(alt, prev, day, riseAlt, false))
	return sun
}

// dayLength is 0 or 24 hours beyond the polar circles, where there is no rise
// or set. In Tampere the sun rises and sets every day.
func dayLength(day time.Time, s Site, rise, set *time.Time) int {
	if rise != nil && set != nil {
		return int(set.Sub(*rise).Seconds())
	}
	if a, _ := SunAltAz(day.Add(12*time.Hour), s); a > 0 {
		return 24 * 3600
	}
	return 0
}

func moonDay(day, at time.Time, s Site) Moon {
	next := day.AddDate(0, 0, 1)
	alt := func(t time.Time) float64 { a, _ := MoonAltAz(t, s); return a }
	return Moon{
		PhaseAngle:   moonPhaseAngle(at),
		Illumination: moonIllumination(at),
		Rise:         crossing(alt, day, next, riseAlt, true),
		Set:          crossing(alt, day, next, riseAlt, false),
		NextNew:      nextPhase(at, 0),
		NextFull:     nextPhase(at, 180),
	}
}

// nextPhase finds the next time the moon's phase angle reaches target. The
// angle grows about 12 degrees a day, so a 6-hour scan can't miss it.
func nextPhase(from time.Time, target float64) time.Time {
	ahead := func(t time.Time) float64 { return rev(target - moonPhaseAngle(t)) }
	lo := from
	for hi := from.Add(6 * time.Hour); ; hi = hi.Add(6 * time.Hour) {
		if ahead(hi) > ahead(lo) { // wrapped around: passed the target
			for hi.Sub(lo) > time.Minute {
				mid := lo.Add(hi.Sub(lo) / 2)
				if ahead(mid) > ahead(lo) {
					hi = mid
				} else {
					lo = mid
				}
			}
			return hi.UTC().Truncate(time.Minute)
		}
		lo = hi
	}
}

// tonight checks each planet from the day's noon to the next, while the sky is
// past civil twilight. In the Finnish midsummer no time qualifies: no planets.
func tonight(day time.Time, s Site) []Planet {
	const step = 10 * time.Minute
	planets := []struct {
		name string
		o    elements
	}{{"Merkurius", mercury}, {"Venus", venus}, {"Mars", mars}, {"Jupiter", jupiter}, {"Saturnus", saturn}}

	from := day.Add(12 * time.Hour)
	to := from.Add(24 * time.Hour)
	result := make([]Planet, 0, len(planets))
	for _, pl := range planets {
		p := Planet{Name: pl.name}
		for t := from; t.Before(to); t = t.Add(step) {
			if sun, _ := SunAltAz(t, s); sun > civilAlt {
				continue
			}
			alt, az := planetAltAz(pl.o, t, s)
			if alt < minPlanetAlt {
				continue
			}
			when := t.UTC()
			if !p.Visible {
				p.Visible, p.From = true, &when
			}
			p.To = &when
			if alt > p.Alt {
				p.Alt, p.Az, p.BestAt = alt, az, &when
			}
		}
		result = append(result, p)
	}
	return result
}

// Event is a coming event in the sky. Time is null if only the date is known.
type Event struct {
	Date string     `json:"date"` // local date, YYYY-MM-DD
	Time *time.Time `json:"time"`
	Kind string     `json:"kind"` // "season", "eclipse" or "meteors"
	Name string     `json:"name"`
	Note string     `json:"note"`
}

// eclipses seen from Tampere, as far as the list goes. Dates and kinds are from
// NASA's catalogue (eclipse.gsfc.nasa.gov, Espenak); what shows in Tampere was
// calculated with JPL Horizons for this place. Left out: eclipses below our
// horizon, and penumbral ones, which the eye hardly notices. The moment is the
// deepest point seen from here. To be extended before 2030 ends.
var eclipses = []struct {
	at         time.Time
	name, note string
}{
	{time.Date(2027, 8, 2, 9, 22, 0, 0, time.UTC), "Osittainen auringonpimennys", "Kuu peittää 14 % läpimitasta"},
	{time.Date(2028, 1, 12, 4, 14, 0, 0, time.UTC), "Osittainen kuunpimennys", "Hyvin pieni, 7 %"},
	{time.Date(2028, 12, 31, 16, 53, 0, 0, time.UTC), "Täydellinen kuunpimennys", "Näkyy uudenvuodenaattona"},
	{time.Date(2029, 6, 12, 3, 6, 0, 0, time.UTC), "Osittainen auringonpimennys", "Kuu peittää 20 % läpimitasta"},
	{time.Date(2029, 12, 20, 22, 43, 0, 0, time.UTC), "Täydellinen kuunpimennys", "Kuu korkealla"},
	{time.Date(2030, 6, 1, 5, 39, 0, 0, time.UTC), "Osittainen auringonpimennys", "Kuu peittää 61 % läpimitasta"},
}

// meteorShowers: the yearly peak night, which may vary by a day. The usual
// list of the International Meteor Organization, without those poorly seen in
// Finland or in our bright summer nights.
var meteorShowers = []struct {
	month      time.Month
	day        int
	name, note string
}{
	{time.January, 3, "Kvadrantidit", "Tähdenlentoja, huippu yöllä"},
	{time.April, 22, "Lyridit", "Tähdenlentoja, huippu yöllä"},
	{time.August, 12, "Perseidit", "Vuoden tunnetuimmat tähdenlennot"},
	{time.October, 21, "Orionidit", "Tähdenlentoja, huippu yöllä"},
	{time.November, 17, "Leonidit", "Tähdenlentoja, huippu yöllä"},
	{time.December, 14, "Geminidit", "Vuoden runsaimmat tähdenlennot"},
}

// seasons: the sun's ecliptic longitude at each.
var seasons = []struct {
	lon        float64
	name, note string
}{
	{0, "Kevätpäiväntasaus", "Päivä ja yö yhtä pitkät"},
	{90, "Kesäpäivänseisaus", "Vuoden pisin päivä"},
	{180, "Syyspäiväntasaus", "Päivä ja yö yhtä pitkät"},
	{270, "Talvipäivänseisaus", "Vuoden lyhin päivä"},
}

// seasonTime finds when the sun reaches a longitude in a year. Its apparent
// place needs two small corrections, each worth minutes here: aberration (the
// Earth's motion shifts where the sun appears) and nutation (the Earth's axis
// wobbles, on the 18.6-year cycle of the moon's orbit).
func seasonTime(year int, lon float64) time.Time {
	ahead := func(t time.Time) float64 {
		d := dayNumber(t)
		l, _ := sunPosition(d)
		const aberration = -0.00569
		nutation := -0.00478 * sind(moonOrbit.n0+moonOrbit.n1*d)
		return rev(lon - (l + aberration + nutation))
	}
	lo := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	for hi := lo.AddDate(0, 0, 1); ; hi = hi.AddDate(0, 0, 1) {
		if ahead(hi) > ahead(lo) {
			for hi.Sub(lo) > time.Minute/2 {
				mid := lo.Add(hi.Sub(lo) / 2)
				if ahead(mid) > ahead(lo) {
					hi = mid
				} else {
					lo = mid
				}
			}
			return hi.Round(time.Minute)
		}
		lo = hi
	}
}

// upcomingEvents lists the next n events from day on, soonest first.
func upcomingEvents(day time.Time, n int) []Event {
	loc := day.Location()
	var events []Event
	add := func(t time.Time, kind, name, note string) {
		at := t.UTC()
		if local := t.In(loc); !local.Before(day) {
			events = append(events, Event{Date: local.Format(time.DateOnly), Time: &at, Kind: kind, Name: name, Note: note})
		}
	}
	for _, e := range eclipses {
		add(e.at, "eclipse", e.name, e.note)
	}
	for year := day.Year(); year <= day.Year()+1; year++ {
		for _, s := range seasons {
			// The date only: this formula is good to about 8 minutes.
			at := seasonTime(year, s.lon).In(loc)
			if !at.Before(day) {
				events = append(events, Event{Date: at.Format(time.DateOnly), Kind: "season", Name: s.name, Note: s.note})
			}
		}
		for _, m := range meteorShowers {
			date := time.Date(year, m.month, m.day, 0, 0, 0, 0, loc)
			if !date.Before(day) {
				events = append(events, Event{Date: date.Format(time.DateOnly), Kind: "meteors", Name: m.name, Note: m.note})
			}
		}
	}
	slices.SortStableFunc(events, func(a, b Event) int {
		if a.Date != b.Date {
			if a.Date < b.Date {
				return -1
			}
			return 1
		}
		return 0
	})
	if len(events) > n {
		events = events[:n]
	}
	return events
}

// Package ical reads calendar events from iCalendar (.ics) data, as served
// by Google Calendar's "secret address in iCal format", and expands
// recurring events into individual occurrences.
//
// An .ics file is plain text, one property per line:
//
//	BEGIN:VEVENT
//	SUMMARY:Jalkapallo
//	DTSTART;TZID=Europe/Helsinki:20261027T163000
//	DTEND;TZID=Europe/Helsinki:20261027T180000
//	RRULE:FREQ=WEEKLY;BYDAY=TU
//	END:VEVENT
//
// Long lines are "folded": a line starting with a space continues the
// previous one. Recurrence rules (RRULE) are expanded with rrule-go.
package ical

import (
	"bufio"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/teambition/rrule-go"
)

// Event is one VEVENT from the file.
type Event struct {
	UID          string
	Summary      string
	Start, End   time.Time
	AllDay       bool
	RRule        string      // recurrence rule, e.g. "FREQ=WEEKLY;BYDAY=TU"; empty if one-off
	ExDates      []time.Time // occurrences removed from the recurrence
	RecurrenceID time.Time   // set if this event replaces one occurrence of a recurring event
	Cancelled    bool
}

// Occurrence is one concrete happening of an event.
type Occurrence struct {
	Summary    string
	Start, End time.Time
	AllDay     bool
}

// Parse reads the events from r. Times without a time zone are taken to
// be in loc.
func Parse(r io.Reader, loc *time.Location) ([]Event, error) {
	lines, err := unfold(r)
	if err != nil {
		return nil, err
	}

	var events []Event
	var ev *Event
	depth := 0 // nesting inside the event, e.g. a VALARM reminder
	for _, line := range lines {
		name, params, value := splitProperty(line)
		switch {
		case name == "BEGIN" && value == "VEVENT" && ev == nil:
			ev = &Event{}
		case ev == nil:
			continue
		case name == "BEGIN":
			depth++
		case name == "END" && depth > 0:
			depth--
		case name == "END" && value == "VEVENT":
			if !ev.Start.IsZero() {
				finish(ev)
				events = append(events, *ev)
			}
			ev = nil
		case depth > 0:
			continue // properties of a reminder etc.
		default:
			setProperty(ev, name, params, value, loc)
		}
	}
	return events, nil
}

func setProperty(ev *Event, name string, params map[string]string, value string, loc *time.Location) {
	switch name {
	case "UID":
		ev.UID = value
	case "SUMMARY":
		ev.Summary = unescape(value)
	case "DTSTART":
		ev.Start, ev.AllDay = parseTime(value, params, loc)
	case "DTEND":
		ev.End, _ = parseTime(value, params, loc)
	case "DURATION":
		if d, ok := parseDuration(value); ok && !ev.Start.IsZero() {
			ev.End = ev.Start.Add(d)
		}
	case "RRULE":
		ev.RRule = value
	case "EXDATE":
		for _, v := range strings.Split(value, ",") {
			t, _ := parseTime(v, params, loc)
			if !t.IsZero() {
				ev.ExDates = append(ev.ExDates, t)
			}
		}
	case "RECURRENCE-ID":
		ev.RecurrenceID, _ = parseTime(value, params, loc)
	case "STATUS":
		ev.Cancelled = value == "CANCELLED"
	}
}

// finish fills in a missing end: all-day events last one day, others are
// instants.
func finish(ev *Event) {
	if !ev.End.After(ev.Start) {
		if ev.AllDay {
			ev.End = ev.Start.AddDate(0, 0, 1)
		} else {
			ev.End = ev.Start
		}
	}
}

// Expand returns the occurrences that overlap [from, to), sorted by start.
func Expand(events []Event, from, to time.Time) []Occurrence {
	// Occurrences replaced by a separate (moved or cancelled) event.
	replaced := map[string]bool{}
	for _, ev := range events {
		if !ev.RecurrenceID.IsZero() {
			replaced[occurrenceKey(ev.UID, ev.RecurrenceID)] = true
		}
	}

	out := []Occurrence{}
	add := func(ev Event, start, end time.Time) {
		if start.Before(to) && (end.After(from) || (end.Equal(start) && !start.Before(from))) {
			out = append(out, Occurrence{Summary: ev.Summary, Start: start, End: end, AllDay: ev.AllDay})
		}
	}

	for _, ev := range events {
		if ev.Cancelled {
			continue
		}
		if ev.RRule == "" {
			add(ev, ev.Start, ev.End)
			continue
		}

		opt, err := rrule.StrToROption(ev.RRule)
		if err != nil {
			add(ev, ev.Start, ev.End) // unreadable rule: show at least the first one
			continue
		}
		opt.Dtstart = ev.Start
		rule, err := rrule.NewRRule(*opt)
		if err != nil {
			add(ev, ev.Start, ev.End)
			continue
		}

		duration := ev.End.Sub(ev.Start)
		days := daysBetween(ev.Start, ev.End)
		// Start earlier by the duration, so occurrences already in progress at `from` count.
		for _, start := range rule.Between(from.Add(-duration), to, true) {
			if replaced[occurrenceKey(ev.UID, start)] || excluded(ev, start) {
				continue
			}
			end := start.Add(duration)
			if ev.AllDay {
				end = start.AddDate(0, 0, days) // whole days, also across DST changes
			}
			add(ev, start, end)
		}
	}

	slices.SortFunc(out, func(a, b Occurrence) int { return a.Start.Compare(b.Start) })
	return out
}

func occurrenceKey(uid string, start time.Time) string {
	return uid + "@" + start.UTC().Format(time.RFC3339)
}

func excluded(ev Event, start time.Time) bool {
	for _, ex := range ev.ExDates {
		if ex.Equal(start) {
			return true
		}
	}
	return false
}

func daysBetween(start, end time.Time) int {
	days := int((end.Sub(start) + 12*time.Hour) / (24 * time.Hour)) // rounded
	return max(days, 1)
}

// unfold reads the lines, joining folded continuation lines.
func unfold(r io.Reader) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(lines) > 0 {
			lines[len(lines)-1] += line[1:]
			continue
		}
		lines = append(lines, line)
	}
	return lines, scanner.Err()
}

// splitProperty splits `DTSTART;TZID=Europe/Helsinki:20261027T163000` into
// name "DTSTART", params {"TZID": "Europe/Helsinki"} and the value.
func splitProperty(line string) (name string, params map[string]string, value string) {
	inQuotes := false
	colon := -1
	for i, c := range line {
		if c == '"' {
			inQuotes = !inQuotes
		} else if c == ':' && !inQuotes {
			colon = i
			break
		}
	}
	if colon < 0 {
		return "", nil, ""
	}
	parts := strings.Split(line[:colon], ";")
	params = map[string]string{}
	for _, p := range parts[1:] {
		if k, v, ok := strings.Cut(p, "="); ok {
			params[strings.ToUpper(k)] = strings.Trim(v, `"`)
		}
	}
	return strings.ToUpper(parts[0]), params, line[colon+1:]
}

// parseTime reads a date ("20261027", all-day) or date-time in UTC
// ("20261027T143000Z"), in a named zone (TZID param) or local to loc.
func parseTime(value string, params map[string]string, loc *time.Location) (time.Time, bool) {
	if params["TZID"] != "" {
		if tz, err := time.LoadLocation(params["TZID"]); err == nil {
			loc = tz
		}
	}
	if params["VALUE"] == "DATE" || len(value) == 8 {
		t, err := time.ParseInLocation("20060102", value, loc)
		if err != nil {
			return time.Time{}, false
		}
		return t, true
	}
	if strings.HasSuffix(value, "Z") {
		t, err := time.Parse("20060102T150405Z", value)
		if err != nil {
			return time.Time{}, false
		}
		return t, false
	}
	t, err := time.ParseInLocation("20060102T150405", value, loc)
	if err != nil {
		return time.Time{}, false
	}
	return t, false
}

// parseDuration reads durations like "PT1H30M", "P1D" or "P2W".
func parseDuration(s string) (time.Duration, bool) {
	s = strings.TrimPrefix(s, "+")
	if !strings.HasPrefix(s, "P") {
		return 0, false
	}
	units := map[byte]time.Duration{
		'W': 7 * 24 * time.Hour, 'D': 24 * time.Hour,
		'H': time.Hour, 'M': time.Minute, 'S': time.Second,
	}
	var total time.Duration
	n := 0
	for i := 1; i < len(s); i++ {
		c := s[i]
		switch {
		case c == 'T':
		case c >= '0' && c <= '9':
			n = n*10 + int(c-'0')
		case units[c] != 0:
			total += time.Duration(n) * units[c]
			n = 0
		default:
			return 0, false
		}
	}
	return total, true
}

// unescape turns iCal text escapes back into characters: \, \; \n \\
func unescape(s string) string {
	return strings.NewReplacer(`\,`, ",", `\;`, ";", `\n`, " ", `\N`, " ", `\\`, `\`).Replace(s)
}

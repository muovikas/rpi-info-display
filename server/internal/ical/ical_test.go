package ical

import (
	"strings"
	"testing"
	"time"
)

var helsinki = mustLoad("Europe/Helsinki")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, helsinki)
	if err != nil {
		panic(err)
	}
	return t
}

// A calendar like Google sends: CRLF line ends, a folded line, a reminder,
// escaped text, a weekly event with one date removed and one moved, an
// all-day event and a cancelled event.
var sample = strings.ReplaceAll(`BEGIN:VCALENDAR
VERSION:2.0
X-WR-TIMEZONE:Europe/Helsinki
BEGIN:VEVENT
UID:football@google.com
SUMMARY:Jalkapallo\, harjoitus
DTSTART;TZID=Europe/Helsinki:20261006T163000
DTEND;TZID=Europe/Helsinki:20261006T180000
RRULE:FREQ=WEEKLY;BYDAY=TU
EXDATE;TZID=Europe/Helsinki:20261103T163000
BEGIN:VALARM
ACTION:DISPLAY
SUMMARY:Reminder text that must not replace the title
TRIGGER:-PT30M
END:VALARM
END:VEVENT
BEGIN:VEVENT
UID:football@google.com
RECURRENCE-ID;TZID=Europe/Helsinki:20261027T163000
SUMMARY:Jalkapallo (siirretty)
DTSTART;TZID=Europe/Helsinki:20261027T173000
DTEND;TZID=Europe/Helsinki:20261027T190000
END:VEVENT
BEGIN:VEVENT
UID:trip@google.com
SUMMARY:Mökkiviikonl
 oppu
DTSTART;VALUE=DATE:20261030
DTEND;VALUE=DATE:20261102
END:VEVENT
BEGIN:VEVENT
UID:dentist@google.com
SUMMARY:Hammaslääkäri
DTSTART:20261028T080000Z
DTEND:20261028T090000Z
END:VEVENT
BEGIN:VEVENT
UID:cancelled@google.com
SUMMARY:Peruttu
STATUS:CANCELLED
DTSTART:20261028T120000Z
END:VEVENT
END:VCALENDAR
`, "\n", "\r\n")

func parseSample(t *testing.T) []Event {
	t.Helper()
	events, err := Parse(strings.NewReader(sample), helsinki)
	if err != nil {
		t.Fatal(err)
	}
	return events
}

func TestParse(t *testing.T) {
	events := parseSample(t)
	if len(events) != 5 {
		t.Fatalf("got %d events, want 5", len(events))
	}
	football := events[0]
	if football.Summary != "Jalkapallo, harjoitus" {
		t.Errorf("summary = %q (escape not undone, or reminder text leaked)", football.Summary)
	}
	if !football.Start.Equal(at("2026-10-06 16:30")) || !football.End.Equal(at("2026-10-06 18:00")) {
		t.Errorf("football = %v – %v", football.Start, football.End)
	}
	if len(football.ExDates) != 1 || !football.ExDates[0].Equal(at("2026-11-03 16:30")) {
		t.Errorf("exdates = %v", football.ExDates)
	}
	if trip := events[2]; trip.Summary != "Mökkiviikonloppu" || !trip.AllDay {
		t.Errorf("trip = %+v (folded line not joined?)", trip)
	}
	if dentist := events[3]; !dentist.Start.Equal(at("2026-10-28 10:00")) {
		t.Errorf("dentist starts %v, want 10:00 Finnish time", dentist.Start.In(helsinki))
	}
}

func TestExpand(t *testing.T) {
	events := parseSample(t)
	from, to := at("2026-10-27 00:00"), at("2026-11-11 00:00")
	got := []string{}
	for _, o := range Expand(events, from, to) {
		got = append(got, o.Start.In(helsinki).Format("01-02 15:04")+" "+o.Summary)
	}
	want := []string{
		"10-27 17:30 Jalkapallo (siirretty)", // moved occurrence replaces 16:30
		"10-28 10:00 Hammaslääkäri",
		"10-30 00:00 Mökkiviikonloppu",
		// 11-03 removed by EXDATE
		"11-10 16:30 Jalkapallo, harjoitus",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("occurrences:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestExpandKeepsAllDayLengthAndLocalTimeAcrossDST(t *testing.T) {
	events := parseSample(t)
	occ := Expand(events, at("2026-10-01 00:00"), at("2026-10-31 00:00"))
	for _, o := range occ {
		if o.Summary == "Mökkiviikonloppu" && !o.End.Equal(at("2026-11-02 00:00")) {
			t.Errorf("trip ends %v, want 2.11. 00:00", o.End)
		}
		// Clocks went back on 25.10.; weekly 16:30 must stay 16:30 local time.
		if o.Summary == "Jalkapallo, harjoitus" && o.Start.In(helsinki).Format("15:04") != "16:30" {
			t.Errorf("football at %v, want 16:30 local", o.Start.In(helsinki))
		}
	}
}

func TestExpandIncludesEventInProgress(t *testing.T) {
	events := parseSample(t)
	// Saturday 31.10.: the all-day trip started on Friday but is still on.
	occ := Expand(events, at("2026-10-31 00:00"), at("2026-11-01 00:00"))
	if len(occ) != 1 || occ[0].Summary != "Mökkiviikonloppu" {
		t.Errorf("occurrences = %+v", occ)
	}
}

func TestParseDuration(t *testing.T) {
	tests := map[string]time.Duration{
		"PT1H30M": 90 * time.Minute,
		"P1D":     24 * time.Hour,
		"P2W":     14 * 24 * time.Hour,
		"PT45S":   45 * time.Second,
	}
	for in, want := range tests {
		if got, ok := parseDuration(in); !ok || got != want {
			t.Errorf("parseDuration(%q) = %v, %v; want %v", in, got, ok, want)
		}
	}
	if _, ok := parseDuration("1H"); ok {
		t.Error("expected failure for a value without P")
	}
}

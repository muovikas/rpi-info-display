package calendar

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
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

const ics = `BEGIN:VCALENDAR
BEGIN:VEVENT
UID:a
SUMMARY:Aamupala
DTSTART;TZID=Europe/Helsinki:20261027T070000
DTEND;TZID=Europe/Helsinki:20261027T073000
END:VEVENT
BEGIN:VEVENT
UID:b
SUMMARY:Palaveri
DTSTART;TZID=Europe/Helsinki:20261027T090000
DTEND;TZID=Europe/Helsinki:20261027T110000
END:VEVENT
BEGIN:VEVENT
UID:c
SUMMARY:Synttärit
DTSTART;VALUE=DATE:20261027
END:VEVENT
BEGIN:VEVENT
UID:d
SUMMARY:Ensi viikolla
DTSTART;TZID=Europe/Helsinki:20261104T120000
DTEND;TZID=Europe/Helsinki:20261104T130000
END:VEVENT
END:VCALENDAR
`

func TestFetchAndUpcoming(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, ics)
	}))
	defer server.Close()

	events, err := Fetch(context.Background(), server.Client(), []string{server.URL}, helsinki)
	if err != nil {
		t.Fatal(err)
	}

	s := Upcoming(events, at("2026-10-27 10:00"), helsinki, 7)
	got := []string{}
	for _, e := range s.Events {
		got = append(got, e.Title)
	}
	// Aamupala has ended; Palaveri is in progress; Synttärit is all day today;
	// "Ensi viikolla" (4.11.) is past the 7 days (27.10.–2.11.).
	if want := "Synttärit,Palaveri"; strings.Join(got, ",") != want {
		t.Errorf("events = %v, want %s", got, want)
	}
}

func TestErrorsNeverContainTheSecretAddress(t *testing.T) {
	secret := "http://127.0.0.1:1/calendar/ical/secret-token/basic.ics" // nothing listens on port 1
	_, err := Fetch(context.Background(), &http.Client{Timeout: time.Second}, []string{secret}, helsinki)
	if err == nil {
		t.Fatal("expected an error")
	}
	// The host (calendar.google.com) may appear in network errors; the
	// secret token in the path must not.
	if strings.Contains(err.Error(), "secret-token") {
		t.Errorf("error leaks the secret address: %v", err)
	}
}

func TestHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "gone", http.StatusNotFound)
	}))
	defer server.Close()
	_, err := Fetch(context.Background(), server.Client(), []string{server.URL}, helsinki)
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("err = %v", err)
	}
}

func TestUpcomingEmpty(t *testing.T) {
	if s := Upcoming(nil, time.Now(), helsinki, 7); s.Events == nil {
		t.Error("events must be [] in JSON, not null")
	}
}

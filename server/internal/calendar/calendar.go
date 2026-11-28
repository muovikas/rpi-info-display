// Package calendar fetches the family calendar from its secret iCal
// address(es) and lists the events of the coming days.
//
// The iCal address is a secret (anyone with it can read the calendar), so
// it is never written to logs or error messages.
package calendar

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/ical"
)

// Fetch downloads and parses the calendars at urls. Times without a time
// zone are taken to be in loc.
func Fetch(ctx context.Context, client *http.Client, urls []string, loc *time.Location) ([]ical.Event, error) {
	var events []ical.Event
	for i, u := range urls {
		evs, err := fetchOne(ctx, client, u, loc)
		if err != nil {
			// Identify the calendar by its position only, never by its address.
			return nil, fmt.Errorf("calendar %d: %w", i+1, err)
		}
		events = append(events, evs...)
	}
	return events, nil
}

func fetchOne(ctx context.Context, client *http.Client, address string, loc *time.Location) ([]ical.Event, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, errors.New("invalid address")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, withoutURL(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return ical.Parse(resp.Body, loc)
}

// withoutURL drops the address from network errors, which normally look
// like `Get "https://calendar.google.com/…/basic.ics": dial tcp: …`.
func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}

// Summary is the JSON for GET /api/calendar. Mirrored in web/src/api/types.ts.
type Summary struct {
	Configured bool    `json:"configured"` // false if no iCal address is set
	Events     []Event `json:"events"`
}

// NotConfigured is the summary when no calendar address is set.
func NotConfigured() Summary {
	return Summary{Configured: false, Events: []Event{}}
}

// Event is one occurrence. All-day events run from midnight to midnight
// (end exclusive), in Finnish time.
type Event struct {
	Title  string    `json:"title"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	AllDay bool      `json:"allDay"`
}

// Upcoming lists the events from now until the end of the `days`-day
// period starting today, sorted by start. Events that already ended are
// left out; ones in progress are kept.
func Upcoming(events []ical.Event, now time.Time, loc *time.Location, days int) Summary {
	y, m, d := now.In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, loc)

	out := []Event{}
	for _, o := range ical.Expand(events, today, today.AddDate(0, 0, days)) {
		ended := o.End.Before(now) || (o.End.Equal(now) && o.End.After(o.Start))
		if ended || (o.End.Equal(o.Start) && o.Start.Before(now)) {
			continue
		}
		out = append(out, Event{Title: o.Summary, Start: o.Start, End: o.End, AllDay: o.AllDay})
	}
	return Summary{Configured: true, Events: out}
}

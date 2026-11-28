// Package nameday looks up Finnish name days in a local file, namedays.json.
// The file is typed in from a printed calendar and is not in git: the list is
// © Helsingin yliopisto, so it stays on our own machines. Name days don't
// depend on the year, so the file is read once at startup.
//
// Format: every day of a leap year, as "MM-DD", with an empty list for days
// that have no names:
//
//	{ "01-01": [], "01-02": ["Aapeli"], "01-03": ["Elmeri", "Elmo"], … }
package nameday

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

const daysInLeapYear = 366

// Book holds the name days. Reading it is safe from many requests at once,
// because nothing changes it after Load.
type Book struct {
	days map[string][]string
}

// Load reads the file. On an error the returned Book is still usable: its
// Names reports the problem, so the page shows "–" and the server keeps running.
func Load(path string) (*Book, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return &Book{}, fmt.Errorf("name days: %w", err)
	}
	var days map[string][]string
	if err := json.Unmarshal(data, &days); err != nil {
		return &Book{}, fmt.Errorf("name days: %s: %w", path, err)
	}
	if err := check(days); err != nil {
		return &Book{}, fmt.Errorf("name days: %s: %w", path, err)
	}
	return &Book{days: days}, nil
}

// check finds a damaged file now, not on the day a bad entry is needed.
func check(days map[string][]string) error {
	if len(days) != daysInLeapYear {
		return fmt.Errorf("%d days, want %d", len(days), daysInLeapYear)
	}
	for day := range days {
		// 2024 is a leap year, so "02-29" is valid. Parse also rejects "13-01".
		if _, err := time.Parse("2006-01-02", "2024-"+day); err != nil {
			return fmt.Errorf("bad date %q", day)
		}
	}
	return nil
}

// Names returns the names for date, e.g. ["Amanda", "Nina"]. The list is empty
// if the date has no names, such as Christmas Day. The context isn't needed for
// a local lookup; it is there because the API's NamedaySource interface has it.
func (b *Book) Names(_ context.Context, date time.Time) ([]string, error) {
	if b.days == nil {
		return nil, errors.New("name days: no list loaded")
	}
	return b.days[date.Format("01-02")], nil
}

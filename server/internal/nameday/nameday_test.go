package nameday

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// writeBook writes a complete year of made-up names (the real list isn't in
// git), with the given days changed, and returns the file's path.
func writeBook(t *testing.T, changes map[string][]string) string {
	t.Helper()
	days := map[string][]string{}
	for d := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() == 2024; d = d.AddDate(0, 0, 1) {
		days[d.Format("01-02")] = []string{"Testi"}
	}
	for day, names := range changes {
		if names == nil {
			delete(days, day)
		} else {
			days[day] = names
		}
	}
	data, err := json.Marshal(days)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "namedays.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNames(t *testing.T) {
	book, err := Load(writeBook(t, map[string][]string{
		"12-06": {"Esimerkki", "Malli"},
		"12-25": {},
		"02-29": {"Karkaus"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		date time.Time
		want []string
	}{
		{time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC), []string{"Esimerkki", "Malli"}},
		{time.Date(2031, 12, 6, 23, 59, 0, 0, time.UTC), []string{"Esimerkki", "Malli"}}, // the year doesn't matter
		{time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), []string{}},
		{time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC), []string{"Karkaus"}},
	}
	for _, tt := range tests {
		got, err := book.Names(context.Background(), tt.date)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.date.Format(time.DateOnly), got, tt.want)
		}
		if got == nil {
			t.Errorf("%s: nil list would become JSON null", tt.date.Format(time.DateOnly))
		}
	}
}

func TestLoadRejectsBadFiles(t *testing.T) {
	notJSON := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(notJSON, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := map[string]string{
		"missing file": filepath.Join(t.TempDir(), "nothing.json"),
		"not JSON":     notJSON,
		"a day short":  writeBook(t, map[string][]string{"03-15": nil}),
		"bad date":     writeBook(t, map[string][]string{"03-15": nil, "13-01": {"Testi"}}),
	}
	for name, path := range tests {
		t.Run(name, func(t *testing.T) {
			book, err := Load(path)
			if err == nil {
				t.Fatal("expected an error")
			}
			// The server keeps running; the widget gets an error and shows "–".
			if _, err := book.Names(context.Background(), time.Now()); err == nil {
				t.Error("Names should report that no list is loaded")
			}
		})
	}
}

func Example() {
	book := &Book{days: map[string][]string{"06-20": {"Into"}}}
	names, _ := book.Names(context.Background(), time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC))
	fmt.Println(names)
	// Output: [Into]
}

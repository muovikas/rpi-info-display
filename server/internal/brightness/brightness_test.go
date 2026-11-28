package brightness

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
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

// at returns a Helsinki time on a winter day.
func at(hour, minute int) time.Time {
	return time.Date(2026, 11, 10, hour, minute, 0, 0, helsinki)
}

// fakeScreen records the levels set, and fails while err is set.
type fakeScreen struct {
	levels []int
	err    error
}

func (f *fakeScreen) set(_ context.Context, level int) error {
	if f.err != nil {
		return f.err
	}
	f.levels = append(f.levels, level)
	return nil
}

// newTest returns a controller with a fake screen and a clock set to *clock.
func newTest(t *testing.T, clock *time.Time) (*Controller, *fakeScreen) {
	t.Helper()
	screen := &fakeScreen{}
	c := NewController(filepath.Join(t.TempDir(), "brightness.json"), screen.set, true, helsinki)
	c.now = func() time.Time { return *clock }
	return c, screen
}

func TestIsNight(t *testing.T) {
	overMidnight := Settings{NightStart: 22 * 60, NightEnd: 6 * 60}
	sameDay := Settings{NightStart: 1 * 60, NightEnd: 5 * 60}
	noNight := Settings{NightStart: 22 * 60, NightEnd: 22 * 60}
	tests := []struct {
		s      Settings
		minute int
		want   bool
	}{
		{overMidnight, 21*60 + 59, false},
		{overMidnight, 22 * 60, true},
		{overMidnight, 0, true},
		{overMidnight, 5*60 + 59, true},
		{overMidnight, 6 * 60, false},
		{sameDay, 0, false},
		{sameDay, 3 * 60, true},
		{sameDay, 5 * 60, false},
		{noNight, 22 * 60, false},
	}
	for _, tt := range tests {
		if got := tt.s.IsNight(tt.minute); got != tt.want {
			t.Errorf("%+v IsNight(%d) = %v, want %v", tt.s, tt.minute, got, tt.want)
		}
	}
}

func TestCheck(t *testing.T) {
	if err := Defaults().Check(); err != nil {
		t.Errorf("defaults: %v", err)
	}
	// The night may go below 0 (the page darkens the picture); the day may not.
	if err := (Settings{DayLevel: 5, NightLevel: -90}).Check(); err != nil {
		t.Errorf("night at -90: %v", err)
	}
	bad := []Settings{
		{DayLevel: 0, NightLevel: 10, NightStart: 0, NightEnd: 0},
		{DayLevel: 4, NightLevel: 10, NightStart: 0, NightEnd: 0},
		{DayLevel: 100, NightLevel: -91, NightStart: 0, NightEnd: 0},
		{DayLevel: 100, NightLevel: 101, NightStart: 0, NightEnd: 0},
		{DayLevel: 100, NightLevel: 10, NightStart: -1, NightEnd: 0},
		{DayLevel: 100, NightLevel: 10, NightStart: 0, NightEnd: 24 * 60},
	}
	for _, s := range bad {
		if s.Check() == nil {
			t.Errorf("%+v: no error", s)
		}
	}
}

func TestDayAndNightLevels(t *testing.T) {
	clock := at(12, 0)
	c, _ := newTest(t, &clock)

	if s := c.Status(); s.Night || s.Level != 100 {
		t.Errorf("noon: %+v", s)
	}
	clock = at(23, 0)
	if s := c.Status(); !s.Night || s.Level != 10 {
		t.Errorf("23:00: %+v", s)
	}
}

func TestUpdatePreviewsAndSaves(t *testing.T) {
	clock := at(12, 0)
	c, _ := newTest(t, &clock)

	s := Defaults()
	s.NightLevel = 20
	status, err := c.Update(s)
	if err != nil {
		t.Fatal(err)
	}
	if !status.Preview || status.Level != 20 {
		t.Errorf("night level should be previewed during the day: %+v", status)
	}
	clock = clock.Add(PreviewTime)
	if got := c.Status(); got.Preview || got.Level != 100 {
		t.Errorf("after the preview: %+v", got)
	}

	// A new controller reads the saved settings.
	again := NewController(c.path, nil, true, helsinki)
	if again.settings != s {
		t.Errorf("loaded %+v, want %+v", again.settings, s)
	}
}

func TestUpdateRejectsBadSettings(t *testing.T) {
	clock := at(12, 0)
	c, _ := newTest(t, &clock)
	if _, err := c.Update(Settings{DayLevel: 1, NightLevel: 10}); err == nil {
		t.Error("no error for a level below the minimum")
	}
	if c.Status().Settings != Defaults() {
		t.Error("bad settings were taken into use")
	}
}

func TestApplySetsOnlyChanges(t *testing.T) {
	clock := at(21, 59)
	c, screen := newTest(t, &clock)
	ctx := context.Background()

	c.apply(ctx, false)
	c.apply(ctx, false)
	clock = at(22, 0)
	c.apply(ctx, false)
	if want := []int{100, 10}; !slices.Equal(screen.levels, want) {
		t.Errorf("levels set = %v, want %v", screen.levels, want)
	}
}

func TestApplyRetriesLater(t *testing.T) {
	clock := at(12, 0)
	c, screen := newTest(t, &clock)
	ctx := context.Background()

	screen.err = errors.New("no monitor")
	c.apply(ctx, false)
	if !c.Status().Failed {
		t.Error("failure not reported")
	}
	screen.err = nil
	c.apply(ctx, false) // too soon
	if len(screen.levels) != 0 {
		t.Errorf("retried right away: %v", screen.levels)
	}
	clock = clock.Add(retryAfter)
	c.apply(ctx, false)
	if !slices.Equal(screen.levels, []int{100}) || c.Status().Failed {
		t.Errorf("after retry: levels %v, failed %v", screen.levels, c.Status().Failed)
	}
}

func TestBelowZeroKeepsBacklightAtZero(t *testing.T) {
	clock := at(23, 0)
	c, screen := newTest(t, &clock)
	s := Defaults()
	s.NightLevel = -60
	if _, err := c.Update(s); err != nil {
		t.Fatal(err)
	}
	if got := c.Status().Level; got != -60 {
		t.Errorf("status level = %d, want -60 (for the page's dimmer)", got)
	}
	c.apply(context.Background(), true)
	if !slices.Equal(screen.levels, []int{0}) {
		t.Errorf("backlight set to %v, want [0]", screen.levels)
	}
}

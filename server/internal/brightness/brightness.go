// Package brightness dims the screen at night.
//
// The screen has two brightness levels, one for the day and one for the
// night, and the times when the night starts and ends. They are set on the
// display's Settings tab and saved to a small JSON file, so they survive a
// restart. A touch doesn't change the level: brightening the screen in a dark
// room was blinding.
//
// The backend (not the web page) keeps the schedule, so night mode works even
// while the browser is restarting. The level is changed with the ddcutil
// program, which talks to the monitor over the HDMI cable (DDC/CI). Without
// ddcutil (e.g. on the development PC) the level is only logged.
package brightness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

const (
	// MinLevel keeps the day screen readable: at 0 some panels turn the
	// backlight fully off, and a black screen gives no hint how to undo it.
	MinLevel = 5
	// MinNightLevel goes below 0: the panel's backlight at 0 is still very
	// bright in a dark room. Below 0 the backlight stays at 0 and the page
	// darkens the picture too: -60 leaves 40 % of it (see Dimmer.tsx).
	// Not all the way to -100, so the screen never looks switched off.
	MinNightLevel = -90
	MaxLevel      = 100

	// PreviewTime is how long a changed level is shown right after moving its
	// slider, e.g. the night level during the day.
	PreviewTime = 5 * time.Second

	// Often enough that a preview ends on time. A check that finds
	// the level unchanged costs next to nothing.
	checkInterval = 5 * time.Second
	// After a failed change (e.g. the monitor not ready yet at boot) the
	// level is tried again after this long, not on every check.
	retryAfter = 5 * time.Minute
)

// Settings are the user's choices. Times are minutes after midnight
// (1320 = 22:00), which keeps them easy to step and compare.
type Settings struct {
	DayLevel   int `json:"dayLevel"`   // percent
	NightLevel int `json:"nightLevel"` // percent
	NightStart int `json:"nightStart"` // minutes after midnight
	NightEnd   int `json:"nightEnd"`   // minutes after midnight
}

// Defaults are used until the user changes something.
func Defaults() Settings {
	return Settings{DayLevel: 100, NightLevel: 10, NightStart: 22 * 60, NightEnd: 6 * 60}
}

// Check returns an error if a setting is out of range.
func (s Settings) Check() error {
	if s.DayLevel < MinLevel || s.DayLevel > MaxLevel {
		return fmt.Errorf("day level %d not within %d–%d", s.DayLevel, MinLevel, MaxLevel)
	}
	if s.NightLevel < MinNightLevel || s.NightLevel > MaxLevel {
		return fmt.Errorf("night level %d not within %d–%d", s.NightLevel, MinNightLevel, MaxLevel)
	}
	for _, minute := range []int{s.NightStart, s.NightEnd} {
		if minute < 0 || minute >= 24*60 {
			return fmt.Errorf("time %d not within 0–1439 minutes", minute)
		}
	}
	return nil
}

// IsNight reports whether minute (after midnight) is within the night. The
// night usually crosses midnight (22:00–06:00). Equal start and end mean no
// night at all.
func (s Settings) IsNight(minute int) bool {
	if s.NightStart <= s.NightEnd {
		return minute >= s.NightStart && minute < s.NightEnd
	}
	return minute >= s.NightStart || minute < s.NightEnd
}

// Status is the JSON for /api/brightness. Mirrored in web/src/api/types.ts.
// The Settings fields appear at the top level (Go "embeds" the struct).
type Status struct {
	Settings
	Night bool `json:"night"` // it is night by the schedule
	// The level the screen should have now. Below 0: backlight 0, and the
	// page darkens the picture by that many percent.
	Level int `json:"level"`
	// Preview is true for a moment after a slider moved: Level is then the
	// slider's level, not the one the schedule gives.
	Preview bool `json:"preview"`
	// HasControl is false if ddcutil is not installed (levels only logged).
	HasControl bool `json:"hasControl"`
	// Failed is true if the last change of level failed.
	Failed bool `json:"failed"`
}

// Setter changes the screen's brightness to level percent.
type Setter func(ctx context.Context, level int) error

// FindSetter returns ddcutil if it is installed, otherwise a setter that
// only logs, and whether real control is available.
func FindSetter() (Setter, bool) {
	if _, err := exec.LookPath("ddcutil"); err != nil {
		return func(_ context.Context, level int) error {
			log.Printf("brightness: %d%% (ddcutil not installed, nothing changed)", level)
			return nil
		}, false
	}
	return ddcutil, true
}

// ddcutil sets VCP feature 10 (brightness) over DDC/CI.
func ddcutil(ctx context.Context, level int) error {
	// exec.CommandContext stops the program if it takes longer than ctx allows.
	out, err := exec.CommandContext(ctx, "ddcutil", "setvcp", "10", strconv.Itoa(level)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ddcutil: %w: %s", err, bytes.TrimSpace(out))
	}
	return nil
}

// Controller keeps the screen at the right level. Safe for concurrent use.
type Controller struct {
	path       string // settings file
	set        Setter
	hasControl bool
	loc        *time.Location
	now        func() time.Time // time.Now; tests use a fake clock
	kick       chan struct{}    // tells Run to apply a change right away

	mu           sync.Mutex
	settings     Settings
	previewLevel int
	previewUntil time.Time
	failed       bool

	// Used only by the Run goroutine.
	applied int // last level set successfully, -1 if none
	retryAt time.Time
}

// NewController loads the settings from path (defaults if the file doesn't
// exist yet). Call Run to start changing the brightness.
func NewController(path string, set Setter, hasControl bool, loc *time.Location) *Controller {
	c := &Controller{
		path:       path,
		set:        set,
		hasControl: hasControl,
		loc:        loc,
		now:        time.Now,
		kick:       make(chan struct{}, 1),
		settings:   Defaults(),
		applied:    -1,
	}
	if s, err := load(path); err == nil {
		c.settings = s
	} else if !errors.Is(err, os.ErrNotExist) {
		log.Printf("brightness: %v (using defaults)", err)
	}
	return c
}

func load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := s.Check(); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

// save writes to a temporary file first and then renames it, so a power cut
// in the middle never leaves a half-written settings file.
func save(path string, s Settings) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Status returns the settings and the level the screen should have now.
func (c *Controller) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.statusLocked()
}

// statusLocked expects c.mu to be held ("Locked" in the name says so).
func (c *Controller) statusLocked() Status {
	now := c.now()
	local := now.In(c.loc)
	night := c.settings.IsNight(local.Hour()*60 + local.Minute())

	level := c.settings.DayLevel
	if night {
		level = c.settings.NightLevel
	}
	preview := now.Before(c.previewUntil)
	if preview {
		level = c.previewLevel
	}
	return Status{
		Settings:   c.settings,
		Night:      night,
		Level:      level,
		Preview:    preview,
		HasControl: c.hasControl,
		Failed:     c.failed,
	}
}

// Update checks and saves new settings. A changed level is previewed for a
// moment, so moving a slider shows its effect even outside its time of day.
func (c *Controller) Update(s Settings) (Status, error) {
	if err := s.Check(); err != nil {
		return Status{}, err
	}
	if err := save(c.path, s); err != nil {
		log.Printf("brightness: saving settings: %v", err) // still used until restart
	}

	c.mu.Lock()
	old := c.settings
	c.settings = s
	switch {
	case s.NightLevel != old.NightLevel:
		c.previewLevel, c.previewUntil = s.NightLevel, c.now().Add(PreviewTime)
	case s.DayLevel != old.DayLevel:
		c.previewLevel, c.previewUntil = s.DayLevel, c.now().Add(PreviewTime)
	}
	status := c.statusLocked()
	c.mu.Unlock()

	c.applySoon()
	return status, nil
}

// applySoon wakes up Run. The channel holds one message, so many quick
// changes (a slider being dragged) become one ddcutil call.
func (c *Controller) applySoon() {
	select {
	case c.kick <- struct{}{}:
	default: // a kick is already waiting
	}
}

// Run sets the brightness now, then whenever it should change (checked every
// few seconds, and right away after Update), until ctx is cancelled.
func (c *Controller) Run(ctx context.Context) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	c.apply(ctx, false)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.apply(ctx, false)
		case <-c.kick:
			c.apply(ctx, true)
		}
	}
}

// apply sets the screen to the current level if it isn't there yet. After a
// failure it waits retryAfter, unless the user just changed something.
func (c *Controller) apply(ctx context.Context, userChange bool) {
	level := max(c.Status().Level, 0) // the backlight can't go below 0
	if level == c.applied || (!userChange && c.now().Before(c.retryAt)) {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	err := c.set(ctx, level)
	if err != nil {
		log.Printf("brightness: setting %d%%: %v", level, err)
		c.applied, c.retryAt = -1, c.now().Add(retryAfter)
	} else {
		c.applied, c.retryAt = level, time.Time{}
	}
	c.mu.Lock()
	c.failed = err != nil
	c.mu.Unlock()
}

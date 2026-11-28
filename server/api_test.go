package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/astro"
	"github.com/muovikas/rpi-info-display/server/internal/aurora"
	"github.com/muovikas/rpi-info-display/server/internal/brightness"
	"github.com/muovikas/rpi-info-display/server/internal/calendar"
	"github.com/muovikas/rpi-info-display/server/internal/departures"
	"github.com/muovikas/rpi-info-display/server/internal/electricity"
	"github.com/muovikas/rpi-info-display/server/internal/rooms"
	"github.com/muovikas/rpi-info-display/server/internal/rss"
	"github.com/muovikas/rpi-info-display/server/internal/weather"
)

type fakeNamedays struct {
	names []string
	err   error
}

func (f fakeNamedays) Names(context.Context, time.Time) ([]string, error) {
	return f.names, f.err
}

func get(t *testing.T, api *API, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	api.Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestNameday(t *testing.T) {
	api := &API{Namedays: fakeNamedays{names: []string{"Esimerkki", "Malli"}}}
	rec := get(t, api, "/api/nameday?date=2026-12-06")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	want := `{"date":"2026-12-06","names":["Esimerkki","Malli"]}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestNamedayRejectsBadDate(t *testing.T) {
	api := &API{Namedays: fakeNamedays{}}
	for _, path := range []string{"/api/nameday", "/api/nameday?date=bad", "/api/nameday?date=2026-13-01"} {
		if rec := get(t, api, path); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", path, rec.Code)
		}
	}
}

func TestWeatherNotYetAvailable(t *testing.T) {
	api := &API{Weather: func() (weather.Summary, bool) { return weather.Summary{}, false }}
	if rec := get(t, api, "/api/weather"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

func TestWeather(t *testing.T) {
	api := &API{Weather: func() (weather.Summary, bool) {
		return weather.Summary{Place: "Tampere"}, true
	}}
	rec := get(t, api, "/api/weather")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"place":"Tampere"`) {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestElectricity(t *testing.T) {
	api := &API{Electricity: func() (electricity.Summary, bool) {
		return electricity.Summary{VATPercent: 25.5, Prices: []electricity.Price{}}, true
	}}
	rec := get(t, api, "/api/electricity")
	if want := `{"vatPercent":25.5,"prices":[]}`; strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("status = %d, body = %s, want %s", rec.Code, rec.Body.String(), want)
	}

	api.Electricity = func() (electricity.Summary, bool) { return electricity.Summary{}, false }
	if rec := get(t, api, "/api/electricity"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

func TestDepartures(t *testing.T) {
	api := &API{Departures: func() (departures.Summary, bool) {
		return departures.Summary{Configured: true, Departures: []departures.Departure{}}, true
	}}
	rec := get(t, api, "/api/departures")
	if want := `{"configured":true,"departures":[]}`; strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("status = %d, body = %s, want %s", rec.Code, rec.Body.String(), want)
	}

	api.Departures = func() (departures.Summary, bool) { return departures.Summary{}, false }
	if rec := get(t, api, "/api/departures"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

func TestCalendar(t *testing.T) {
	api := &API{Calendar: func() (calendar.Summary, bool) { return calendar.NotConfigured(), true }}
	rec := get(t, api, "/api/calendar")
	if want := `{"configured":false,"events":[]}`; strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("status = %d, body = %s, want %s", rec.Code, rec.Body.String(), want)
	}

	api.Calendar = func() (calendar.Summary, bool) { return calendar.Summary{}, false }
	if rec := get(t, api, "/api/calendar"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

func TestNews(t *testing.T) {
	api := &API{News: func() (rss.Summary, bool) {
		return rss.Summary{Headlines: []rss.Headline{{Title: "Otsikko", Link: "https://yle.fi/a/1"}}}, true
	}}
	rec := get(t, api, "/api/news")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Otsikko"`) {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	api.News = func() (rss.Summary, bool) { return rss.Summary{}, false }
	if rec := get(t, api, "/api/news"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

func TestRooms(t *testing.T) {
	api := &API{Rooms: func() (rooms.Summary, bool) { return rooms.NotConfigured(), true }}
	rec := get(t, api, "/api/rooms")
	if want := `{"configured":false,"rooms":[]}`; strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("status = %d, body = %s, want %s", rec.Code, rec.Body.String(), want)
	}

	api.Rooms = func() (rooms.Summary, bool) { return rooms.Summary{}, false }
	if rec := get(t, api, "/api/rooms"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

func TestNamedaySourceFails(t *testing.T) {
	api := &API{Namedays: fakeNamedays{err: errors.New("network down")}}
	if rec := get(t, api, "/api/nameday?date=2026-12-06"); rec.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", rec.Code)
	}
}

// fakeBrightness accepts any settings and reports what it was given.
type fakeBrightness struct {
	status brightness.Status
}

func (f *fakeBrightness) Status() brightness.Status { return f.status }
func (f *fakeBrightness) Update(s brightness.Settings) (brightness.Status, error) {
	if err := s.Check(); err != nil {
		return brightness.Status{}, err
	}
	f.status.Settings = s
	return f.status, nil
}

func send(t *testing.T, api *API, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	api.Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestBrightness(t *testing.T) {
	screen := &fakeBrightness{}
	api := &API{Brightness: screen}

	body := `{"dayLevel":80,"nightLevel":10,"nightStart":1320,"nightEnd":360}`
	if rec := send(t, api, http.MethodPut, "/api/brightness", body); rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d: %s", rec.Code, rec.Body)
	}
	if screen.status.DayLevel != 80 {
		t.Errorf("settings not updated: %+v", screen.status.Settings)
	}
	rec := get(t, api, "/api/brightness")
	if !strings.Contains(rec.Body.String(), `"dayLevel":80`) {
		t.Errorf("GET body = %s", rec.Body)
	}

	for _, bad := range []string{"not json", `{"dayLevel":0,"nightLevel":10}`} {
		if rec := send(t, api, http.MethodPut, "/api/brightness", bad); rec.Code != http.StatusBadRequest {
			t.Errorf("PUT %s: status = %d, want 400", bad, rec.Code)
		}
	}
}

func TestAstronomy(t *testing.T) {
	var asked time.Time
	api := &API{
		Astronomy: func(date time.Time) astro.Summary {
			asked = date
			return astro.Summary{Date: date.Format(time.DateOnly), Place: "Tampere"}
		},
		Aurora: func() (aurora.Summary, bool) { return aurora.Summary{Kp: 2, MaxKp: 5, Chance: aurora.Likely}, true },
	}
	rec := get(t, api, "/api/astronomy?date=2026-12-06")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if asked.Format(time.DateOnly) != "2026-12-06" {
		t.Errorf("asked for %s", asked)
	}
	// The summary's fields sit at the top level, next to the forecast.
	var got struct {
		Date   string `json:"date"`
		Aurora *struct {
			Chance string `json:"chance"`
		} `json:"aurora"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Date != "2026-12-06" || got.Aurora == nil || got.Aurora.Chance != "likely" {
		t.Errorf("body %s", rec.Body)
	}
}

func TestAstronomyWithoutForecast(t *testing.T) {
	api := &API{
		Astronomy: func(time.Time) astro.Summary { return astro.Summary{} },
		Aurora:    func() (aurora.Summary, bool) { return aurora.Summary{}, false },
	}
	rec := get(t, api, "/api/astronomy?date=2026-12-06")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"aurora":null`) {
		t.Errorf("status %d, body %s: the sky must work without the forecast", rec.Code, rec.Body)
	}
}

func TestAstronomyRejectsBadDate(t *testing.T) {
	api := &API{}
	for _, path := range []string{"/api/astronomy", "/api/astronomy?date=bad"} {
		if rec := get(t, api, path); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d", path, rec.Code)
		}
	}
}

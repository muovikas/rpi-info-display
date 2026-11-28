package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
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

// Response types are mirrored in web/src/api/types.ts. The json:"..." tags
// give the field names the web page sees. Types built by a data package
// (e.g. weather.Summary) are defined there.

// NamedayResponse is the JSON for GET /api/nameday?date=YYYY-MM-DD.
type NamedayResponse struct {
	Date  string   `json:"date"`
	Names []string `json:"names"`
}

// AstronomyResponse is the JSON for GET /api/astronomy?date=YYYY-MM-DD. Aurora
// is null before the first successful forecast. Mirrored in web/src/api/types.ts.
type AstronomyResponse struct {
	astro.Summary
	Aurora *aurora.Summary `json:"aurora"`
}

// NamedaySource looks up name days. An interface, so tests can use a fake.
type NamedaySource interface {
	Names(ctx context.Context, date time.Time) ([]string, error)
}

// BrightnessControl is the screen's night mode (brightness.Controller).
type BrightnessControl interface {
	Status() brightness.Status
	Update(brightness.Settings) (brightness.Status, error)
}

// API holds the data sources and serves them as JSON under /api/.
type API struct {
	Namedays NamedaySource
	// Weather returns the current summary, or false before the first
	// successful fetch from FMI.
	Weather func() (weather.Summary, bool)
	// Electricity returns today's and tomorrow's prices, or false before the
	// first successful fetch.
	Electricity func() (electricity.Summary, bool)
	// Departures returns the next buses, or false before any Nysse data
	// (timetable or real time) has been fetched.
	Departures func() (departures.Summary, bool)
	// Calendar returns the coming events, or false before the first
	// successful fetch.
	Calendar func() (calendar.Summary, bool)
	// News returns the headlines, or false before the first successful fetch.
	News func() (rss.Summary, bool)
	// Rooms returns the room temperatures from Home Assistant, or false
	// before the first successful fetch.
	Rooms func() (rooms.Summary, bool)
	// Astronomy calculates the sky for a date; it needs no network.
	Astronomy func(date time.Time) astro.Summary
	// Aurora returns the forecast, or false before the first successful fetch.
	Aurora func() (aurora.Summary, bool)
	// Brightness sets the screen brightness by the day/night schedule.
	Brightness BrightnessControl
}

// Register adds the API routes to mux.
func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/nameday", a.nameday)
	mux.HandleFunc("GET /api/astronomy", a.astronomy)
	mux.HandleFunc("GET /api/weather", a.weather)
	mux.HandleFunc("GET /api/electricity", a.electricity)
	mux.HandleFunc("GET /api/departures", a.departures)
	mux.HandleFunc("GET /api/calendar", a.calendar)
	mux.HandleFunc("GET /api/news", a.news)
	mux.HandleFunc("GET /api/rooms", a.rooms)
	// The only route that changes something: the Settings tab saves the
	// brightness settings.
	mux.HandleFunc("GET /api/brightness", a.brightness)
	mux.HandleFunc("PUT /api/brightness", a.updateBrightness)
}

func (a *API) brightness(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.Brightness.Status())
}

func (a *API) updateBrightness(w http.ResponseWriter, r *http.Request) {
	var settings brightness.Settings
	// MaxBytesReader: the settings are tiny, refuse anything bigger.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&settings); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	status, err := a.Brightness.Update(settings)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *API) rooms(w http.ResponseWriter, _ *http.Request) {
	summary, ok := a.Rooms()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "room readings not available yet")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (a *API) news(w http.ResponseWriter, _ *http.Request) {
	summary, ok := a.News()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "news not available yet")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (a *API) calendar(w http.ResponseWriter, _ *http.Request) {
	summary, ok := a.Calendar()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "calendar not available yet")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (a *API) departures(w http.ResponseWriter, _ *http.Request) {
	summary, ok := a.Departures()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "departures not available yet")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (a *API) electricity(w http.ResponseWriter, _ *http.Request) {
	summary, ok := a.Electricity()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "electricity prices not available yet")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (a *API) weather(w http.ResponseWriter, _ *http.Request) {
	summary, ok := a.Weather()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "weather not available yet")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (a *API) nameday(w http.ResponseWriter, r *http.Request) {
	dateParam := r.URL.Query().Get("date")
	date, err := time.Parse(time.DateOnly, dateParam)
	if err != nil {
		writeError(w, http.StatusBadRequest, "date=YYYY-MM-DD required")
		return
	}

	names, err := a.Namedays.Names(r.Context(), date)
	if err != nil {
		log.Printf("nameday %s: %v", dateParam, err)
		writeError(w, http.StatusBadGateway, "name day service unavailable")
		return
	}
	writeJSON(w, http.StatusOK, NamedayResponse{Date: dateParam, Names: names})
}

func (a *API) astronomy(w http.ResponseWriter, r *http.Request) {
	date, err := time.Parse(time.DateOnly, r.URL.Query().Get("date"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "date=YYYY-MM-DD required")
		return
	}
	response := AstronomyResponse{Summary: a.Astronomy(date)}
	if forecast, ok := a.Aurora(); ok {
		response.Aurora = &forecast
	}
	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

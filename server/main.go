// Command info-display is the backend of the home info display.
//
// It serves:
//   - /api/...  JSON data for the page, fetched from external APIs and cached
//   - /         the built React app from WEB_DIR (in production on the Pi;
//     during development Vite serves the page and proxies /api/ here)
//
// Configuration comes from environment variables:
//
//	PORT         port to listen on (default 3000)
//	WEB_DIR      folder with the built web app (default "web")
//	FMI_STATION       FMI station for temperature (default 101118, Tampere-Pirkkala airport)
//	FMI_WIND_STATION  FMI station for wind (default 101118, Tampere-Pirkkala airport)
//	FMI_PLACE         place name for the FMI forecast (default Tampere)
//	PRICE_VAT_PERCENT VAT added to electricity prices (default 25.5)
//	NYSSE_STOPS       comma-separated Nysse stop codes (none by default: set yours)
//	DIGITRANSIT_API_KEY  key for the Digitransit Routing API (secret; for the buses)
//	CALENDAR_ICS_URLS secret iCal address(es) of the family calendar, comma-separated
//	NEWS_FEEDS        RSS feeds for the news ticker (default Yle Pääuutiset)
//	HA_URL            local Home Assistant, e.g. http://homeassistant.local:8123
//	HA_TOKEN          Home Assistant long-lived access token (secret)
//	ROOMS_FILE        room-to-sensor mapping (default rooms.json)
//	NAMEDAYS_FILE     name day list, not in git (default namedays.json)
//	SKY_LAT, SKY_LON  place of the sky calculations (default Tampere)
//
// The screen brightness settings (Settings tab) are saved to brightness.json
// in the working folder.
//
// In development, scripts/dev.ps1 reads these from server/.env.
//
// `go run . -ha-sensors` lists Home Assistant's temperature and humidity
// sensors (for filling in rooms.json) and exits.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // built-in time zone data, so "Europe/Helsinki" works everywhere

	"github.com/muovikas/rpi-info-display/server/internal/astro"
	"github.com/muovikas/rpi-info-display/server/internal/aurora"
	"github.com/muovikas/rpi-info-display/server/internal/brightness"
	"github.com/muovikas/rpi-info-display/server/internal/calendar"
	"github.com/muovikas/rpi-info-display/server/internal/departures"
	"github.com/muovikas/rpi-info-display/server/internal/digitransit"
	"github.com/muovikas/rpi-info-display/server/internal/electricity"
	"github.com/muovikas/rpi-info-display/server/internal/elering"
	"github.com/muovikas/rpi-info-display/server/internal/fmi"
	"github.com/muovikas/rpi-info-display/server/internal/homeassistant"
	"github.com/muovikas/rpi-info-display/server/internal/ical"
	"github.com/muovikas/rpi-info-display/server/internal/nameday"
	"github.com/muovikas/rpi-info-display/server/internal/refresh"
	"github.com/muovikas/rpi-info-display/server/internal/rooms"
	"github.com/muovikas/rpi-info-display/server/internal/rss"
	"github.com/muovikas/rpi-info-display/server/internal/weather"
)

func main() {
	listSensors := flag.Bool("ha-sensors", false, "list Home Assistant temperature/humidity sensors and exit")
	flag.Parse()
	if *listSensors {
		os.Exit(printHASensors())
	}

	port := envOr("PORT", "3000")
	webDir := envOr("WEB_DIR", "web")
	place := envOr("FMI_PLACE", "Tampere")

	helsinki, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	httpClient := &http.Client{Timeout: 10 * time.Second, Transport: newTransport()}

	// Weather is fetched in the background every 15 minutes.
	fmiClient := fmi.NewClient(httpClient, fmi.Config{
		Station:     envOr("FMI_STATION", "101118"),
		WindStation: envOr("FMI_WIND_STATION", "101118"),
		Place:       place,
	})
	weatherData := refresh.Start(ctx, "weather", 15*time.Minute, time.Minute,
		func(ctx context.Context) (weather.Data, error) {
			return weather.Fetch(ctx, fmiClient, time.Now())
		})

	// Electricity prices are fetched every hour; tomorrow's prices are
	// published around 14:00 Finnish time.
	eleringClient := elering.NewClient(httpClient)
	priceData := refresh.Start(ctx, "electricity", time.Hour, time.Minute,
		func(ctx context.Context) ([]elering.Price, error) {
			return electricity.Fetch(ctx, eleringClient, time.Now(), helsinki)
		})
	vatPercent, err := strconv.ParseFloat(envOr("PRICE_VAT_PERCENT", "25.5"), 64)
	if err != nil {
		log.Fatalf("PRICE_VAT_PERCENT: %v", err)
	}

	// Nysse departures from Digitransit (timetable + real time in one
	// query), every 30 seconds. Optional: needs a free API key.
	var stopIDs []string
	for _, code := range splitList(os.Getenv("NYSSE_STOPS")) {
		stopIDs = append(stopIDs, digitransit.StopID(code))
	}
	var buses *refresh.Value[[]digitransit.Departure]
	if key := os.Getenv("DIGITRANSIT_API_KEY"); key != "" {
		busClient := digitransit.NewClient(httpClient, key)
		buses = refresh.Start(ctx, "nysse", 30*time.Second, 30*time.Second,
			func(ctx context.Context) ([]digitransit.Departure, error) {
				return busClient.Departures(ctx, stopIDs, 8)
			})
	} else {
		log.Print("DIGITRANSIT_API_KEY not set: the bus box stays empty")
	}

	// Family calendar, refreshed every 10 minutes. Optional: without an
	// address the calendar box just says it isn't set up.
	calendarURLs := splitList(os.Getenv("CALENDAR_ICS_URLS"))
	var calendarEvents *refresh.Value[[]ical.Event]
	if len(calendarURLs) > 0 {
		calendarEvents = refresh.Start(ctx, "calendar", 10*time.Minute, time.Minute,
			func(ctx context.Context) ([]ical.Event, error) {
				return calendar.Fetch(ctx, httpClient, calendarURLs, helsinki)
			})
	} else {
		log.Print("CALENDAR_ICS_URLS not set: the calendar box stays empty")
	}

	// Yle headlines for the news ticker, refreshed every 15 minutes.
	newsFeeds := splitList(envOr("NEWS_FEEDS", "https://yle.fi/rss/uutiset/paauutiset"))
	headlines := refresh.Start(ctx, "news", 15*time.Minute, time.Minute,
		func(ctx context.Context) ([]rss.Headline, error) {
			return rss.Fetch(ctx, httpClient, newsFeeds)
		})

	// Room temperatures from the local Home Assistant, every 30 seconds.
	// Optional: without HA_URL and HA_TOKEN the floor plan shows no values.
	var haStates *refresh.Value[[]homeassistant.State]
	roomSensors, err := rooms.LoadConfig(envOr("ROOMS_FILE", "rooms.json"))
	if err != nil {
		log.Printf("rooms: %v (the floor plan shows no values)", err)
	}
	if haClient := newHAClient(httpClient); haClient != nil {
		haStates = refresh.Start(ctx, "home assistant", 30*time.Second, 30*time.Second, haClient.States)
	} else {
		log.Print("HA_URL or HA_TOKEN not set: the floor plan shows no values")
	}

	// Night mode: dims the screen with ddcutil, by the schedule set on the
	// Settings tab. Without ddcutil (on the PC) the levels are only logged.
	setter, hasControl := brightness.FindSetter()
	screen := brightness.NewController("brightness.json", setter, hasControl, helsinki)
	go screen.Run(ctx)

	// A missing list only empties the name day line: Names reports the error.
	namedays, err := nameday.Load(envOr("NAMEDAYS_FILE", "namedays.json"))
	if err != nil {
		log.Printf("%v (the name day shows \"–\")", err)
	}

	// The sky over us: calculated on request, except the aurora forecast,
	// which comes from NOAA once an hour.
	lat, err := strconv.ParseFloat(envOr("SKY_LAT", "61.498"), 64)
	if err != nil {
		log.Fatalf("SKY_LAT: %v", err)
	}
	lon, err := strconv.ParseFloat(envOr("SKY_LON", "23.761"), 64)
	if err != nil {
		log.Fatalf("SKY_LON: %v", err)
	}
	skySite := astro.Site{Lat: lat, Lon: lon}
	skyPlace := envOr("FMI_PLACE", "Tampere")
	auroraForecast := refresh.Start(ctx, "aurora", time.Hour, 5*time.Minute,
		func(ctx context.Context) (aurora.Summary, error) {
			return aurora.Fetch(ctx, httpClient, time.Now())
		})

	api := &API{
		Namedays: namedays,
		Astronomy: func(date time.Time) astro.Summary {
			return astro.Summarize(date, time.Now(), skySite, skyPlace, helsinki)
		},
		Aurora:     auroraForecast.Get,
		Brightness: screen,
		Rooms: func() (rooms.Summary, bool) {
			if haStates == nil {
				return rooms.NotConfigured(), true
			}
			states, ok := haStates.Get()
			if !ok {
				return rooms.Summary{}, false
			}
			return rooms.Summarize(roomSensors, states), true
		},
		News: func() (rss.Summary, bool) {
			items, ok := headlines.Get()
			return rss.Summary{Headlines: items}, ok
		},
		Calendar: func() (calendar.Summary, bool) {
			if calendarEvents == nil {
				return calendar.NotConfigured(), true
			}
			events, ok := calendarEvents.Get()
			if !ok {
				return calendar.Summary{}, false
			}
			return calendar.Upcoming(events, time.Now(), helsinki, 7), true
		},
		Departures: func() (departures.Summary, bool) {
			if buses == nil {
				return departures.NotConfigured(), true
			}
			all, ok := buses.Get()
			if !ok {
				return departures.Summary{}, false
			}
			return departures.Upcoming(all, time.Now()), true
		},
		Weather: func() (weather.Summary, bool) {
			data, ok := weatherData.Get()
			if !ok {
				return weather.Summary{}, false
			}
			return weather.Summarize(place, data, time.Now(), helsinki), true
		},
		Electricity: func() (electricity.Summary, bool) {
			prices, ok := priceData.Get()
			if !ok {
				return electricity.Summary{}, false
			}
			return electricity.Summarize(prices, vatPercent, time.Now(), helsinki), true
		},
	}

	mux := http.NewServeMux()
	api.Register(mux)

	if info, err := os.Stat(webDir); err == nil && info.IsDir() {
		mux.Handle("GET /", noCacheHTML(http.FileServer(http.Dir(webDir))))
		log.Printf("Serving web app from %s", webDir)
	} else {
		log.Printf("No web app at %q (fine in development: Vite serves the page)", webDir)
	}

	// 127.0.0.1 = reachable only from the Pi itself, not from the home network.
	srv := &http.Server{
		Addr:              "127.0.0.1:" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Backend listening at http://%s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

// noCacheHTML makes the browser re-check index.html on every load, so a new
// deploy shows up after a reload. Files under /assets/ have a content hash in
// their name (added by Vite), so they can be cached normally.
func noCacheHTML(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}

// splitList splits a comma-separated setting, ignoring spaces and empty items.
func splitList(s string) []string {
	var items []string
	for _, item := range strings.Split(s, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

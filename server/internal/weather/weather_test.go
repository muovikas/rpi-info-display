package weather

import (
	"math"
	"testing"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/fmi"
)

var helsinki = mustLoad("Europe/Helsinki")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// hourlyForecast makes 4 days of hourly data starting at start (local time).
// Temperature = local hour of day, symbol = 1 except 100+hour at night.
func hourlyForecast(start time.Time) []fmi.ForecastHour {
	hours := []fmi.ForecastHour{}
	for i := range 4 * 24 {
		t := start.Add(time.Duration(i) * time.Hour)
		symbol := 1
		if t.Hour() < 6 {
			symbol = 101
		}
		hours = append(hours, fmi.ForecastHour{Time: t.UTC(), Temperature: float64(t.Hour()), Symbol: symbol})
	}
	return hours
}

func TestSummarize(t *testing.T) {
	now := time.Date(2026, 10, 26, 21, 34, 0, 0, helsinki) // Monday evening
	data := Data{
		Observation: fmi.Observation{
			Time: now.Add(-20 * time.Minute), Temperature: 9.8, WindSpeed: 7,
			WindDirection: 152, Humidity: math.NaN(),
		},
		Forecast: hourlyForecast(time.Date(2026, 10, 26, 21, 0, 0, 0, helsinki)),
	}

	s := Summarize("Tampere", data, now, helsinki)

	if *s.Current.Temperature != 9.8 || s.Current.Humidity != nil {
		t.Errorf("current = %+v", s.Current)
	}
	if s.Current.Symbol != 1 { // 22:00 is closest to 21:34
		t.Errorf("current symbol = %d", s.Current.Symbol)
	}

	wantHours := []int{0, 3, 6, 9, 12} // next hours on the 3-hour grid
	if len(s.Hourly) != len(wantHours) {
		t.Fatalf("hourly = %+v", s.Hourly)
	}
	for i, h := range s.Hourly {
		if got := h.Time.In(helsinki).Hour(); got != wantHours[i] {
			t.Errorf("hourly[%d] at %d:00, want %d:00", i, got, wantHours[i])
		}
	}
	if s.Hourly[0].Symbol != 101 {
		t.Errorf("midnight symbol = %d, want night symbol 101", s.Hourly[0].Symbol)
	}

	wantDays := []string{"2026-10-27", "2026-10-28", "2026-10-29"}
	if len(s.Daily) != len(wantDays) {
		t.Fatalf("daily = %+v", s.Daily)
	}
	for i, d := range s.Daily {
		if d.Date != wantDays[i] || d.MinTemperature != 0 || d.MaxTemperature != 23 || d.Symbol != 1 {
			t.Errorf("daily[%d] = %+v", i, d)
		}
	}
}

func TestSummarizeWithoutForecast(t *testing.T) {
	s := Summarize("Tampere", Data{Observation: fmi.Observation{Temperature: 1}}, time.Now(), helsinki)
	if s.Hourly == nil || s.Daily == nil {
		t.Error("empty lists must be [] in JSON, not null")
	}
}

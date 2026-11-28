// Package weather turns FMI observations and forecasts into what the
// display shows: current conditions, the next hours and the next days.
package weather

import (
	"context"
	"math"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/fmi"
)

const (
	hourlyCount = 5  // forecast columns for the coming hours
	hourlyStep  = 3  // every 3rd hour: 00, 03, 06, …
	dailyCount  = 3  // forecast columns for the coming days
	dayIconHour = 14 // the symbol shown for a day is the one at 14:00
)

// Data is the raw weather data, refreshed in the background.
type Data struct {
	Observation fmi.Observation
	Forecast    []fmi.ForecastHour
}

// Fetch gets fresh observations and a forecast for the next 5 days.
func Fetch(ctx context.Context, client *fmi.Client, now time.Time) (Data, error) {
	obs, err := client.Observation(ctx, now)
	if err != nil {
		return Data{}, err
	}
	forecast, err := client.Forecast(ctx, now.Truncate(time.Hour), now.Add(5*24*time.Hour))
	if err != nil {
		return Data{}, err
	}
	return Data{Observation: obs, Forecast: forecast}, nil
}

// Summary is the JSON for GET /api/weather. Mirrored in web/src/api/types.ts.
type Summary struct {
	Place   string             `json:"place"`
	Current Current            `json:"current"`
	Hourly  []fmi.ForecastHour `json:"hourly"`
	Daily   []Day              `json:"daily"`
}

// Current conditions: measured values plus the forecast symbol for this hour.
// Measured values are null if the station didn't report them.
type Current struct {
	Time          time.Time `json:"time"`
	Temperature   *float64  `json:"temperature"`
	WindSpeed     *float64  `json:"windSpeed"`
	WindDirection *float64  `json:"windDirection"`
	Humidity      *float64  `json:"humidity"`
	Symbol        int       `json:"symbol"`
}

// Day is the forecast for one calendar day.
type Day struct {
	Date           string  `json:"date"` // YYYY-MM-DD
	MinTemperature float64 `json:"minTemperature"`
	MaxTemperature float64 `json:"maxTemperature"`
	Symbol         int     `json:"symbol"`
}

// Summarize builds the summary as of now. Days are calendar days in loc.
func Summarize(place string, data Data, now time.Time, loc *time.Location) Summary {
	obs := data.Observation
	return Summary{
		Place: place,
		Current: Current{
			Time:          obs.Time,
			Temperature:   valueOrNil(obs.Temperature),
			WindSpeed:     valueOrNil(obs.WindSpeed),
			WindDirection: valueOrNil(obs.WindDirection),
			Humidity:      valueOrNil(obs.Humidity),
			Symbol:        currentSymbol(data.Forecast, now),
		},
		Hourly: nextHours(data.Forecast, now, loc),
		Daily:  nextDays(data.Forecast, now, loc),
	}
}

func valueOrNil(v float64) *float64 {
	if math.IsNaN(v) {
		return nil
	}
	return &v
}

// currentSymbol is the symbol of the forecast hour closest to now.
func currentSymbol(forecast []fmi.ForecastHour, now time.Time) int {
	symbol, best := 0, time.Duration(math.MaxInt64)
	for _, h := range forecast {
		if d := h.Time.Sub(now).Abs(); d < best {
			symbol, best = h.Symbol, d
		}
	}
	return symbol
}

// nextHours picks future hours on the 3-hour grid (local time).
func nextHours(forecast []fmi.ForecastHour, now time.Time, loc *time.Location) []fmi.ForecastHour {
	hours := []fmi.ForecastHour{}
	for _, h := range forecast {
		if h.Time.After(now) && h.Time.In(loc).Hour()%hourlyStep == 0 {
			hours = append(hours, h)
			if len(hours) == hourlyCount {
				break
			}
		}
	}
	return hours
}

// nextDays summarizes the days after today: min and max temperature and
// the symbol closest to 14:00.
func nextDays(forecast []fmi.ForecastHour, now time.Time, loc *time.Location) []Day {
	today := now.In(loc).Format(time.DateOnly)
	days := []Day{}
	iconDistance := map[string]int{}

	for _, h := range forecast {
		local := h.Time.In(loc)
		date := local.Format(time.DateOnly)
		if date <= today {
			continue
		}
		if len(days) == 0 || days[len(days)-1].Date != date {
			if len(days) == dailyCount {
				break
			}
			days = append(days, Day{Date: date, MinTemperature: h.Temperature, MaxTemperature: h.Temperature, Symbol: h.Symbol})
			iconDistance[date] = abs(local.Hour() - dayIconHour)
		}
		day := &days[len(days)-1]
		day.MinTemperature = math.Min(day.MinTemperature, h.Temperature)
		day.MaxTemperature = math.Max(day.MaxTemperature, h.Temperature)
		if d := abs(local.Hour() - dayIconHour); d < iconDistance[date] {
			day.Symbol, iconDistance[date] = h.Symbol, d
		}
	}
	return days
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

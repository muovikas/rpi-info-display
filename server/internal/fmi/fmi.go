// Package fmi reads weather observations and forecasts from the Finnish
// Meteorological Institute's open data WFS service (https://opendata.fmi.fi,
// free, no API key). Data license: CC BY 4.0, Finnish Meteorological Institute.
//
// FMI answers in XML. With the "simple" stored queries every value is its
// own element:
//
//	<BsWfs:BsWfsElement>
//	  <BsWfs:Time>2026-10-26T19:10:00Z</BsWfs:Time>
//	  <BsWfs:ParameterName>t2m</BsWfs:ParameterName>
//	  <BsWfs:ParameterValue>9.8</BsWfs:ParameterValue>
//	</BsWfs:BsWfsElement>
package fmi

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://opendata.fmi.fi/wfs"

// Stations and place to read. Station ids are FMI "fmisid" numbers, see
// https://en.ilmatieteenlaitos.fi/observation-stations
type Config struct {
	Station     string // temperature and humidity, e.g. "101118" Tampere-Pirkkala airport
	WindStation string // wind; not every station measures it, e.g. "101118" Tampere-Pirkkala airport
	Place       string // forecast place name, e.g. "Tampere"
}

// Client queries FMI for the configured stations and place.
type Client struct {
	http    *http.Client
	baseURL string
	cfg     Config
}

// NewClient returns a Client for cfg.
func NewClient(httpClient *http.Client, cfg Config) *Client {
	return &Client{http: httpClient, baseURL: defaultBaseURL, cfg: cfg}
}

// Observation holds the latest measured values. Missing values are NaN.
type Observation struct {
	Time          time.Time
	Temperature   float64 // °C
	WindSpeed     float64 // m/s, 10 min average
	WindDirection float64 // degrees, where the wind blows from
	Humidity      float64 // %
}

// ForecastHour is one hour of the forecast.
type ForecastHour struct {
	Time          time.Time `json:"time"`
	Temperature   float64   `json:"temperature"`   // °C
	WindSpeed     float64   `json:"windSpeed"`     // m/s
	Precipitation float64   `json:"precipitation"` // mm during the hour
	Symbol        int       `json:"symbol"`        // FMI SmartSymbol, +100 at night
}

// Observation returns the latest measured values (past hour).
func (c *Client) Observation(ctx context.Context, now time.Time) (Observation, error) {
	points, err := c.observations(ctx, c.cfg.Station, "t2m,rh", now)
	if err != nil {
		return Observation{}, err
	}
	wind, err := c.observations(ctx, c.cfg.WindStation, "ws_10min,wd_10min", now)
	if err != nil {
		return Observation{}, err
	}
	return latestObservation(append(points, wind...))
}

func (c *Client) observations(ctx context.Context, station, params string, now time.Time) ([]point, error) {
	return c.query(ctx, "fmi::observations::weather::simple", url.Values{
		"fmisid":     {station},
		"parameters": {params},
		"starttime":  {now.Add(-time.Hour).UTC().Format(time.RFC3339)},
		"timestep":   {"10"},
	})
}

// Forecast returns hourly forecasts between from and to.
func (c *Client) Forecast(ctx context.Context, from, to time.Time) ([]ForecastHour, error) {
	points, err := c.query(ctx, "fmi::forecast::edited::weather::scandinavia::point::simple", url.Values{
		"place":      {c.cfg.Place},
		"parameters": {"Temperature,WindSpeedMS,Precipitation1h,SmartSymbol"},
		"starttime":  {from.UTC().Format(time.RFC3339)},
		"endtime":    {to.UTC().Format(time.RFC3339)},
		"timestep":   {"60"},
	})
	if err != nil {
		return nil, err
	}
	return forecastHours(points), nil
}

// point is one value from the XML.
type point struct {
	Time  time.Time
	Param string
	Value float64
}

func (c *Client) query(ctx context.Context, storedQuery string, params url.Values) ([]point, error) {
	params.Set("service", "WFS")
	params.Set("version", "2.0.0")
	params.Set("request", "getFeature")
	params.Set("storedquery_id", storedQuery)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("FMI: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("FMI %s: HTTP %d", storedQuery, resp.StatusCode)
	}
	return parse(resp.Body)
}

// The parts of FMI's XML we read. encoding/xml matches the element names
// regardless of their namespace prefix (wfs:, BsWfs:).
type featureCollection struct {
	Members []struct {
		Element struct {
			Time  time.Time `xml:"Time"`
			Name  string    `xml:"ParameterName"`
			Value string    `xml:"ParameterValue"`
		} `xml:"BsWfsElement"`
	} `xml:"member"`
}

func parse(r io.Reader) ([]point, error) {
	var fc featureCollection
	if err := xml.NewDecoder(r).Decode(&fc); err != nil {
		return nil, fmt.Errorf("FMI: reading XML: %w", err)
	}
	points := make([]point, 0, len(fc.Members))
	for _, m := range fc.Members {
		value, err := strconv.ParseFloat(strings.TrimSpace(m.Element.Value), 64)
		if err != nil {
			value = math.NaN() // FMI writes "NaN" for missing values
		}
		points = append(points, point{Time: m.Element.Time, Param: m.Element.Name, Value: value})
	}
	return points, nil
}

// latestObservation picks the newest non-missing value of each parameter.
func latestObservation(points []point) (Observation, error) {
	obs := Observation{
		Temperature: math.NaN(), WindSpeed: math.NaN(),
		WindDirection: math.NaN(), Humidity: math.NaN(),
	}
	fields := map[string]*float64{
		"t2m": &obs.Temperature, "ws_10min": &obs.WindSpeed,
		"wd_10min": &obs.WindDirection, "rh": &obs.Humidity,
	}
	latest := map[string]time.Time{}
	for _, p := range points {
		field, ok := fields[p.Param]
		if !ok || math.IsNaN(p.Value) || !p.Time.After(latest[p.Param]) {
			continue
		}
		*field = p.Value
		latest[p.Param] = p.Time
	}
	obs.Time = latest["t2m"]
	if obs.Time.IsZero() {
		return obs, fmt.Errorf("FMI: no temperature observations")
	}
	return obs, nil
}

// forecastHours groups the values by time. Hours missing the temperature or
// the symbol are left out.
func forecastHours(points []point) []ForecastHour {
	byTime := map[time.Time]*ForecastHour{}
	for _, p := range points {
		h := byTime[p.Time]
		if h == nil {
			h = &ForecastHour{Time: p.Time, Temperature: math.NaN(), Symbol: -1}
			byTime[p.Time] = h
		}
		if math.IsNaN(p.Value) {
			continue
		}
		switch p.Param {
		case "Temperature":
			h.Temperature = p.Value
		case "WindSpeedMS":
			h.WindSpeed = p.Value
		case "Precipitation1h":
			h.Precipitation = p.Value
		case "SmartSymbol":
			h.Symbol = int(p.Value)
		}
	}

	hours := make([]ForecastHour, 0, len(byTime))
	for _, h := range byTime {
		if !math.IsNaN(h.Temperature) && h.Symbol >= 0 {
			hours = append(hours, *h)
		}
	}
	sort.Slice(hours, func(i, j int) bool { return hours[i].Time.Before(hours[j].Time) })
	return hours
}

package fmi

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// element builds one value in FMI's XML format.
func element(t, param, value string) string {
	return fmt.Sprintf(`<wfs:member><BsWfs:BsWfsElement gml:id="x">
  <BsWfs:Location><gml:Point><gml:pos>61.46 23.74</gml:pos></gml:Point></BsWfs:Location>
  <BsWfs:Time>%s</BsWfs:Time>
  <BsWfs:ParameterName>%s</BsWfs:ParameterName>
  <BsWfs:ParameterValue>%s</BsWfs:ParameterValue>
</BsWfs:BsWfsElement></wfs:member>`, t, param, value)
}

func collection(elements ...string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<wfs:FeatureCollection xmlns:wfs="http://www.opengis.net/wfs/2.0"
  xmlns:gml="http://www.opengis.net/gml/3.2" xmlns:BsWfs="http://xml.fmi.fi/schema/wfs/2.0">` +
		strings.Join(elements, "\n") + `</wfs:FeatureCollection>`
}

func TestLatestObservation(t *testing.T) {
	xml := collection(
		element("2026-10-26T19:00:00Z", "t2m", "9.5"),
		element("2026-10-26T19:00:00Z", "rh", "90.0"),
		element("2026-10-26T19:10:00Z", "t2m", "9.8"),
		element("2026-10-26T19:10:00Z", "ws_10min", "7.0"),
		element("2026-10-26T19:10:00Z", "wd_10min", "152.0"),
		element("2026-10-26T19:10:00Z", "rh", "NaN"), // missing: keep the older 90
	)
	points, err := parse(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	obs, err := latestObservation(points)
	if err != nil {
		t.Fatal(err)
	}
	if obs.Temperature != 9.8 || obs.WindSpeed != 7 || obs.WindDirection != 152 || obs.Humidity != 90 {
		t.Errorf("obs = %+v", obs)
	}
	if want := time.Date(2026, 10, 26, 19, 10, 0, 0, time.UTC); !obs.Time.Equal(want) {
		t.Errorf("time = %v, want %v", obs.Time, want)
	}
}

func TestLatestObservationWithoutTemperature(t *testing.T) {
	points, _ := parse(strings.NewReader(collection(element("2026-10-26T19:10:00Z", "t2m", "NaN"))))
	if _, err := latestObservation(points); err == nil {
		t.Error("expected an error")
	}
}

func TestForecastHours(t *testing.T) {
	xml := collection(
		element("2026-10-26T21:00:00Z", "Temperature", "8.0"),
		element("2026-10-26T21:00:00Z", "SmartSymbol", "107"),
		element("2026-10-26T21:00:00Z", "Precipitation1h", "0.2"),
		element("2026-10-26T20:00:00Z", "Temperature", "9.4"),
		element("2026-10-26T20:00:00Z", "WindSpeedMS", "6.2"),
		element("2026-10-26T20:00:00Z", "SmartSymbol", "104"),
		element("2026-10-26T22:00:00Z", "Temperature", "NaN"), // incomplete hour: dropped
		element("2026-10-26T22:00:00Z", "SmartSymbol", "7"),
	)
	points, err := parse(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	hours := forecastHours(points)
	if len(hours) != 2 {
		t.Fatalf("got %d hours, want 2: %+v", len(hours), hours)
	}
	if hours[0].Temperature != 9.4 || hours[0].WindSpeed != 6.2 || hours[0].Symbol != 104 {
		t.Errorf("first hour = %+v", hours[0])
	}
	if hours[1].Symbol != 107 || hours[1].Precipitation != 0.2 {
		t.Errorf("second hour = %+v", hours[1])
	}
}

var testConfig = Config{Station: "100971", WindStation: "101118", Place: "Tampere"}

func TestObservationCombinesStations(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("storedquery_id") != "fmi::observations::weather::simple" {
			t.Errorf("unexpected query %s", r.URL.RawQuery)
		}
		switch q.Get("fmisid") {
		case "100971":
			fmt.Fprint(w, collection(element("2026-10-26T19:10:00Z", "t2m", "-3.5")))
		case "101118":
			fmt.Fprint(w, collection(element("2026-10-26T19:10:00Z", "ws_10min", "5.0")))
		default:
			t.Errorf("unexpected station %s", q.Get("fmisid"))
		}
	}))
	defer api.Close()

	c := NewClient(api.Client(), testConfig)
	c.baseURL = api.URL
	obs, err := c.Observation(context.Background(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if obs.Temperature != -3.5 || obs.WindSpeed != 5 || !math.IsNaN(obs.Humidity) {
		t.Errorf("obs = %+v", obs)
	}
}

func TestClientHTTPError(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "<ExceptionReport/>", http.StatusBadRequest)
	}))
	defer api.Close()

	c := NewClient(api.Client(), testConfig)
	c.baseURL = api.URL
	if _, err := c.Forecast(context.Background(), time.Now(), time.Now().Add(time.Hour)); err == nil {
		t.Error("expected an error")
	}
}

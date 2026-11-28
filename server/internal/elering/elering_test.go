package elering

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	json := `{"success":true,"data":{
		"ee":[{"timestamp":1792987200,"price":50}],
		"fi":[{"timestamp":1792988100,"price":-0.5},{"timestamp":1792987200,"price":1.99}]}}`
	prices, err := parse(strings.NewReader(json))
	if err != nil {
		t.Fatal(err)
	}
	if len(prices) != 2 {
		t.Fatalf("got %d prices, want 2 (Finland only)", len(prices))
	}
	want := time.Date(2026, 10, 26, 4, 0, 0, 0, time.UTC) // = 1792987200
	if !prices[0].Start.Equal(want) || prices[0].EuroPerMWh != 1.99 {
		t.Errorf("first = %+v, want sorted by time", prices[0])
	}
	if prices[1].EuroPerMWh != -0.5 {
		t.Errorf("second = %+v", prices[1])
	}
}

func TestParseRejectsFailure(t *testing.T) {
	if _, err := parse(strings.NewReader(`{"success":false}`)); err == nil {
		t.Error("expected an error")
	}
	if _, err := parse(strings.NewReader(`<html>`)); err == nil {
		t.Error("expected an error")
	}
}

func TestClientSendsRange(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("start") != "2026-10-25T22:00:00.000Z" || q.Get("end") != "2026-10-27T21:59:59.999Z" {
			t.Errorf("unexpected query %s", r.URL.RawQuery)
		}
		fmt.Fprint(w, `{"success":true,"data":{"fi":[]}}`)
	}))
	defer api.Close()

	c := NewClient(api.Client())
	c.baseURL = api.URL
	from := time.Date(2026, 10, 25, 22, 0, 0, 0, time.UTC)
	to := time.Date(2026, 10, 27, 21, 59, 59, 999_000_000, time.UTC)
	if _, err := c.Prices(context.Background(), from, to); err != nil {
		t.Fatal(err)
	}
}

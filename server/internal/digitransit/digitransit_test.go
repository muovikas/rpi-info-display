package digitransit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A shortened real answer (Saturday 31.10.2026; serviceDay = midnight in
// Finland). 36329 s = 10:05:29.
const sampleAnswer = `{"data":{"stops":[
 {"code":"1001","name":"Keskustori A","stoptimesWithoutPatterns":[
  {"serviceDay":1793397600,"scheduledDeparture":36329,"realtimeDeparture":36333,"realtime":true,
   "headsign":"Hervanta","trip":{"gtfsId":"tampere:trip1","tripHeadsign":"Hervanta","route":{"shortName":"3A"}}}]},
 null,
 {"code":"1002","name":"Keskustori B","stoptimesWithoutPatterns":[
  {"serviceDay":1793397600,"scheduledDeparture":37139,"realtimeDeparture":37139,"realtime":false,
   "headsign":null,"trip":{"gtfsId":"tampere:trip2","tripHeadsign":"Hervanta","route":{"shortName":"3B"}}}]}
]}}`

func testServer(t *testing.T, status int, body string, check func(*http.Request)) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if check != nil {
			check(r)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.Client(), "secret-key")
	c.url = srv.URL
	return c
}

func TestDepartures(t *testing.T) {
	c := testServer(t, http.StatusOK, sampleAnswer, func(r *http.Request) {
		if got := r.Header.Get("digitransit-subscription-key"); got != "secret-key" {
			t.Errorf("key header = %q", got)
		}
		var req struct {
			Variables struct {
				IDs []string `json:"ids"`
				N   int      `json:"n"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if strings.Join(req.Variables.IDs, ",") != "tampere:1001,tampere:1002" || req.Variables.N != 8 {
			t.Errorf("variables = %+v", req.Variables)
		}
	})

	deps, err := c.Departures(context.Background(), []string{"tampere:1001", "tampere:1002"}, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 2 {
		t.Fatalf("got %d departures, want 2 (the null stop skipped)", len(deps))
	}
	helsinki, _ := time.LoadLocation("Europe/Helsinki")
	first := deps[0]
	if first.Line != "3A" || first.StopName != "Keskustori A" || first.Headsign != "Hervanta" ||
		!first.Realtime || first.Trip != "tampere:trip1" {
		t.Errorf("first = %+v", first)
	}
	if got := first.Scheduled.In(helsinki).Format("15:04:05"); got != "10:05:29" {
		t.Errorf("scheduled = %s, want 10:05:29", got)
	}
	if d := first.Expected.Sub(first.Scheduled); d != 4*time.Second {
		t.Errorf("expected - scheduled = %s, want 4s", d)
	}
	if deps[1].Headsign != "Hervanta" {
		t.Errorf("headsign should fall back to the trip's: %+v", deps[1])
	}
}

func TestDeparturesErrors(t *testing.T) {
	tests := []struct {
		status int
		body   string
		want   string
	}{
		{http.StatusUnauthorized, "", "check DIGITRANSIT_API_KEY"},
		{http.StatusServiceUnavailable, "", "HTTP 503"},
		{http.StatusOK, `{"errors":[{"message":"bad query"}]}`, "bad query"},
	}
	for _, tt := range tests {
		c := testServer(t, tt.status, tt.body, nil)
		_, err := c.Departures(context.Background(), []string{"tampere:1001"}, 8)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("status %d: err = %v, want %q", tt.status, err, tt.want)
		}
		if err != nil && strings.Contains(err.Error(), "secret-key") {
			t.Errorf("the API key leaked into an error: %v", err)
		}
	}
}

func TestStopID(t *testing.T) {
	if got := StopID("1001"); got != "tampere:1001" {
		t.Errorf("StopID(1001) = %s", got)
	}
	if got := StopID("tampere:1001"); got != "tampere:1001" {
		t.Errorf("an id with a prefix should stay: %s", got)
	}
}

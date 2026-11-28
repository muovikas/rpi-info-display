package homeassistant

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStates(t *testing.T) {
	ha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/states" || r.Header.Get("Authorization") != "Bearer secret-token" {
			t.Errorf("unexpected request %s, auth %q", r.URL, r.Header.Get("Authorization"))
		}
		fmt.Fprint(w, `[
			{"entity_id": "sensor.olohuone_temperature", "state": "21.4",
			 "attributes": {"device_class": "temperature", "unit_of_measurement": "°C",
			                "friendly_name": "Olohuone lämpötila"},
			 "last_updated": "2026-10-27T07:30:00.123456+00:00"},
			{"entity_id": "light.olohuone", "state": "on", "attributes": {"brightness": 128}}
		]`)
	}))
	defer ha.Close()

	c := NewClient(ha.Client(), ha.URL+"/", "secret-token") // trailing slash is fine
	states, err := c.States(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(states) != 2 {
		t.Fatalf("states = %+v", states)
	}
	s := states[0]
	if s.EntityID != "sensor.olohuone_temperature" || s.State != "21.4" ||
		s.Attribute("device_class") != "temperature" || s.LastUpdated.IsZero() {
		t.Errorf("state = %+v", s)
	}
	if states[1].Attribute("device_class") != "" {
		t.Error("missing attribute should be empty")
	}
}

func TestStatesBadToken(t *testing.T) {
	ha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "401: Unauthorized", http.StatusUnauthorized)
	}))
	defer ha.Close()
	_, err := NewClient(ha.Client(), ha.URL, "wrong").States(context.Background())
	if err == nil || !strings.Contains(err.Error(), "HA_TOKEN") {
		t.Errorf("err = %v, want a hint about HA_TOKEN", err)
	}
	if strings.Contains(err.Error(), "wrong") {
		t.Error("error must not contain the token")
	}
}

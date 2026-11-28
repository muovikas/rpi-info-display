package rooms

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/muovikas/rpi-info-display/server/internal/homeassistant"
)

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.json")
	json := `{"rooms": [
		{"id": "olohuone", "temperature": "sensor.oh_t", "humidity": "sensor.oh_h"},
		{"id": "sauna", "temperature": "", "humidity": ""},
		{"id": "varasto", "heater": {"switch": "switch.plug", "power": "sensor.plug_power"}}
	]}`
	if err := os.WriteFile(path, []byte(json), 0o600); err != nil {
		t.Fatal(err)
	}
	rooms, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Sensors{ID: "olohuone", Temperature: "sensor.oh_t", Humidity: "sensor.oh_h"}
	if len(rooms) != 3 || !reflect.DeepEqual(rooms[0], want) || rooms[1].Heater != nil {
		t.Errorf("rooms = %+v", rooms)
	}
	if h := rooms[2].Heater; h == nil || h.Switch != "switch.plug" || h.Power != "sensor.plug_power" {
		t.Errorf("heater = %+v", h)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	if _, err := LoadConfig(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("expected an error for a missing file")
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	_ = os.WriteFile(bad, []byte("{not json"), 0o600)
	if _, err := LoadConfig(bad); err == nil {
		t.Error("expected an error for invalid JSON")
	}
}

func TestSummarize(t *testing.T) {
	rooms := []Sensors{
		{ID: "olohuone", Temperature: "sensor.oh_t", Humidity: "sensor.oh_h"},
		{ID: "wc", Temperature: "sensor.wc_t"},         // no humidity sensor
		{ID: "sauna", Temperature: "sensor.sauna_t"},   // sensor offline
		{ID: "keittio", Temperature: "sensor.missing"}, // not in Home Assistant
	}
	states := []homeassistant.State{
		{EntityID: "sensor.oh_t", State: "21.4"},
		{EntityID: "sensor.oh_h", State: "38"},
		{EntityID: "sensor.wc_t", State: "22.0"},
		{EntityID: "sensor.sauna_t", State: "unavailable"},
	}
	s := Summarize(rooms, states)

	if !s.Configured || len(s.Rooms) != 4 {
		t.Fatalf("summary = %+v", s)
	}
	oh := s.Rooms[0]
	if *oh.Temperature != 21.4 || *oh.Humidity != 38 {
		t.Errorf("olohuone = %v / %v", *oh.Temperature, *oh.Humidity)
	}
	if s.Rooms[1].Humidity != nil {
		t.Error("wc has no humidity sensor")
	}
	if s.Rooms[2].Temperature != nil || s.Rooms[3].Temperature != nil {
		t.Error("unavailable or missing sensors must give null")
	}

	// Only sensors set in rooms.json can be "no connection"; a room without
	// a humidity sensor (wc) is not a fault.
	wantNoConnection := [][]string{{}, {}, {"temperature"}, {"temperature"}}
	for i, want := range wantNoConnection {
		if !slices.Equal(s.Rooms[i].NoConnection, want) {
			t.Errorf("%s noConnection = %v, want %v", s.Rooms[i].ID, s.Rooms[i].NoConnection, want)
		}
	}
}

func TestSummarizeDeadSensorKeepsWorkingValue(t *testing.T) {
	rooms := []Sensors{{ID: "mh", Temperature: "sensor.t", Humidity: "sensor.h"}}
	states := []homeassistant.State{
		{EntityID: "sensor.t", State: "20.5"},
		{EntityID: "sensor.h", State: "unknown"},
	}
	r := Summarize(rooms, states).Rooms[0]
	if r.Temperature == nil || *r.Temperature != 20.5 || !slices.Equal(r.NoConnection, []string{"humidity"}) {
		t.Errorf("reading = %+v", r)
	}
}

func TestSummarizeHeater(t *testing.T) {
	heater := &HeaterSensors{Switch: "switch.plug", Power: "sensor.plug_power"}
	rooms := []Sensors{{ID: "varasto", Heater: heater}}
	tests := []struct {
		name         string
		switchState  string
		power        string
		want         *Heater
		noConnection []string
	}{
		{"on with power", "on", "845.3", &Heater{On: true, Power: ptr(845.3)}, []string{}},
		{"on, power unknown", "on", "unavailable", &Heater{On: true}, []string{}},
		{"off", "off", "0.0", &Heater{On: false}, []string{}},
		{"plug not answering", "unavailable", "", nil, []string{"heater"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			states := []homeassistant.State{
				{EntityID: "switch.plug", State: tt.switchState},
				{EntityID: "sensor.plug_power", State: tt.power},
			}
			r := Summarize(rooms, states).Rooms[0]
			if !reflect.DeepEqual(r.Heater, tt.want) || !slices.Equal(r.NoConnection, tt.noConnection) {
				t.Errorf("heater = %+v, noConnection = %v; want %+v, %v", r.Heater, r.NoConnection, tt.want, tt.noConnection)
			}
		})
	}
}

func TestSummarizeRoomWithoutHeater(t *testing.T) {
	r := Summarize([]Sensors{{ID: "wc"}}, nil).Rooms[0]
	if r.Heater != nil || len(r.NoConnection) != 0 {
		t.Errorf("reading = %+v", r)
	}
}

func ptr(v float64) *float64 { return &v }

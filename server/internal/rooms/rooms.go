// Package rooms maps the rooms of the floor plan to Home Assistant sensors
// and collects their temperature and humidity.
//
// The mapping lives in rooms.json (not secret, kept in git):
//
//	{"rooms": [
//	  {"id": "olohuone", "temperature": "sensor.olohuone_temperature",
//	   "humidity": "sensor.olohuone_humidity"},
//	  {"id": "varasto", "temperature": "…", "humidity": "…",
//	   "heater": {"switch": "switch.varasto_plug", "power": "sensor.varasto_plug_power"}}
//	]}
//
// Room ids match the floor plan in web/src/lib/floorplan.ts. Leave a sensor
// empty ("") if the room doesn't have one; "heater" is optional (a heater on
// a smart plug: its on/off switch and, optionally, its power in watts).
// scripts/ha-sensors.ps1 lists the entity names available in Home Assistant.
package rooms

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/muovikas/rpi-info-display/server/internal/homeassistant"
)

// Sensors names the Home Assistant entities of one room.
type Sensors struct {
	ID          string         `json:"id"`
	Temperature string         `json:"temperature"`
	Humidity    string         `json:"humidity"`
	Heater      *HeaterSensors `json:"heater,omitempty"`
}

// HeaterSensors names a heater's smart plug entities.
type HeaterSensors struct {
	Switch string `json:"switch"` // e.g. "switch.shelly_plug": state "on"/"off"
	Power  string `json:"power"`  // e.g. "sensor.shelly_plug_power", watts; optional
}

// LoadConfig reads the room-to-sensor mapping from a JSON file.
func LoadConfig(path string) ([]Sensors, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg struct {
		Rooms []Sensors `json:"rooms"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg.Rooms, nil
}

// Summary is the JSON for GET /api/rooms. Mirrored in web/src/api/types.ts.
type Summary struct {
	Configured bool      `json:"configured"` // false if Home Assistant is not set up
	Rooms      []Reading `json:"rooms"`
}

// Reading holds a room's latest values; null if there is no value.
type Reading struct {
	ID          string   `json:"id"`
	Temperature *float64 `json:"temperature"`
	Humidity    *float64 `json:"humidity"`
	// The room's heater; null if it has none (or its plug isn't answering).
	Heater *Heater `json:"heater"`
	// Values whose sensor is set in rooms.json but gives no reading
	// ("temperature", "humidity", "heater"): dead battery, out of range,
	// removed from Home Assistant… The display shows these as faults.
	NoConnection []string `json:"noConnection"`
}

// Heater is the state of a heater on a smart plug.
type Heater struct {
	On    bool     `json:"on"`
	Power *float64 `json:"power"` // watts; null if not measured
}

// NotConfigured is the summary when Home Assistant is not set up.
func NotConfigured() Summary {
	return Summary{Configured: false, Rooms: []Reading{}}
}

// Summarize picks each room's values from the Home Assistant states.
func Summarize(rooms []Sensors, states []homeassistant.State) Summary {
	byID := map[string]string{}
	for _, s := range states {
		byID[s.EntityID] = s.State
	}
	readings := []Reading{}
	for _, room := range rooms {
		r := Reading{
			ID:           room.ID,
			Temperature:  number(byID, room.Temperature),
			Humidity:     number(byID, room.Humidity),
			NoConnection: []string{},
		}
		if room.Temperature != "" && r.Temperature == nil {
			r.NoConnection = append(r.NoConnection, "temperature")
		}
		if room.Humidity != "" && r.Humidity == nil {
			r.NoConnection = append(r.NoConnection, "humidity")
		}
		if h := room.Heater; h != nil && h.Switch != "" {
			switch byID[h.Switch] {
			case "on":
				r.Heater = &Heater{On: true, Power: number(byID, h.Power)}
			case "off":
				r.Heater = &Heater{On: false}
			default: // "unavailable", "unknown" or missing: the plug isn't answering
				r.NoConnection = append(r.NoConnection, "heater")
			}
		}
		readings = append(readings, r)
	}
	return Summary{Configured: true, Rooms: readings}
}

// number reads an entity's state as a number; nil if the room has no such
// sensor, it's missing, or its state is "unavailable"/"unknown".
func number(states map[string]string, entityID string) *float64 {
	if entityID == "" {
		return nil
	}
	v, err := strconv.ParseFloat(states[entityID], 64)
	if err != nil {
		return nil
	}
	return &v
}

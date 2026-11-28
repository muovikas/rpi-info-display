package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/muovikas/rpi-info-display/server/internal/homeassistant"
)

// newHAClient returns a Home Assistant client from HA_URL and HA_TOKEN, or
// nil if either is missing.
func newHAClient(httpClient *http.Client) *homeassistant.Client {
	url, token := os.Getenv("HA_URL"), os.Getenv("HA_TOKEN")
	if url == "" || token == "" {
		return nil
	}
	return homeassistant.NewClient(httpClient, url, token)
}

// printHASensors lists the Home Assistant entities that rooms.json can use:
// temperature and humidity sensors, switches (e.g. a heater's smart plug)
// and power sensors. Returns the program's exit code.
func printHASensors() int {
	client := newHAClient(&http.Client{Timeout: 10 * time.Second, Transport: newTransport()})
	if client == nil {
		fmt.Fprintln(os.Stderr, "Set HA_URL and HA_TOKEN in server/.env and run scripts/ha-sensors.ps1.")
		return 1
	}
	states, err := client.States(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	slices.SortFunc(states, func(a, b homeassistant.State) int { return strings.Compare(a.EntityID, b.EntityID) })
	groups := []struct {
		title string
		match func(homeassistant.State) bool
	}{
		{"temperature sensors", deviceClass("temperature")},
		{"humidity sensors", deviceClass("humidity")},
		{"switches (smart plugs)", func(s homeassistant.State) bool { return strings.HasPrefix(s.EntityID, "switch.") }},
		{"power sensors (W)", deviceClass("power")},
	}
	for _, g := range groups {
		fmt.Printf("\n%s:\n", g.title)
		for _, s := range states {
			if g.match(s) {
				fmt.Printf("  %-45s %8s %-3s  %s\n", s.EntityID, s.State,
					s.Attribute("unit_of_measurement"), s.Attribute("friendly_name"))
			}
		}
	}
	return 0
}

func deviceClass(class string) func(homeassistant.State) bool {
	return func(s homeassistant.State) bool { return s.Attribute("device_class") == class }
}

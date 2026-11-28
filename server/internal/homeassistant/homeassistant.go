// Package homeassistant reads sensor values from a local Home Assistant
// through its REST API (https://developers.home-assistant.io/docs/api/rest/).
//
// It needs a long-lived access token: in Home Assistant, click your user
// name (bottom left) -> Security -> Long-lived access tokens -> Create token.
// The token is a secret; it is sent only in the Authorization header.
package homeassistant

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client talks to one Home Assistant instance.
type Client struct {
	http    *http.Client
	baseURL string // e.g. "http://homeassistant.local:8123"
	token   string
}

// NewClient returns a Client for the Home Assistant at baseURL.
func NewClient(httpClient *http.Client, baseURL, token string) *Client {
	return &Client{http: httpClient, baseURL: strings.TrimRight(baseURL, "/"), token: token}
}

// State is the current state of one entity, e.g. a temperature sensor.
type State struct {
	EntityID    string         `json:"entity_id"`
	State       string         `json:"state"` // "21.4", or "unavailable" / "unknown"
	Attributes  map[string]any `json:"attributes"`
	LastUpdated time.Time      `json:"last_updated"`
}

// Attribute returns a text attribute such as "friendly_name" or
// "device_class", or "" if it is missing.
func (s State) Attribute(name string) string {
	if v, ok := s.Attributes[name].(string); ok {
		return v
	}
	return ""
}

// States returns the states of all entities (one request).
func (c *Client) States(ctx context.Context) ([]State, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/states", nil)
	if err != nil {
		return nil, fmt.Errorf("Home Assistant: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Home Assistant: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return nil, fmt.Errorf("Home Assistant: HTTP 401, check HA_TOKEN")
	default:
		return nil, fmt.Errorf("Home Assistant: HTTP %d", resp.StatusCode)
	}

	var states []State
	if err := json.NewDecoder(resp.Body).Decode(&states); err != nil {
		return nil, fmt.Errorf("Home Assistant: %w", err)
	}
	return states, nil
}

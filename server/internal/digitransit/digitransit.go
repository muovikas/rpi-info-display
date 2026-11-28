// Package digitransit reads Nysse (Tampere public transport) departures
// from the Digitransit Routing API: GraphQL, Waltti region data
// (https://digitransit.fi/en/developers/apis/1-routing-api/).
//
// Needs a free API key (DIGITRANSIT_API_KEY, from portal-api.digitransit.fi,
// product "Routing v2 Waltti GTFS"). Data licence CC BY 4.0: Digitransit,
// timetables by Tampereen seudun joukkoliikenne.
//
// One query gives each stop's next departures with the line, destination,
// timetabled time and, for buses being tracked, the real-time estimate.
package digitransit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const defaultURL = "https://api.digitransit.fi/routing/v2/waltti/gtfs/v1"

// Client queries the Routing API.
type Client struct {
	http *http.Client
	url  string
	key  string // secret: sent in a header, never logged
}

// NewClient returns a Client that uses httpClient and the API key.
func NewClient(httpClient *http.Client, key string) *Client {
	return &Client{http: httpClient, url: defaultURL, key: key}
}

// StopID turns a stop code from the stop sign ("1001") into Digitransit's
// id ("tampere:1001"). An id that already has a prefix is kept as is.
func StopID(code string) string {
	if strings.Contains(code, ":") {
		return code
	}
	return "tampere:" + code
}

// Departure is one bus leaving one stop.
type Departure struct {
	Stop      string // stop code, "1001"
	StopName  string // "Keskustori A"
	Line      string // "3A"
	Headsign  string // destination, "Hervanta"
	Trip      string // id of the trip: the same bus at two of our stops has the same one
	Scheduled time.Time
	Expected  time.Time // real-time estimate, or the scheduled time
	Realtime  bool
}

// GraphQL: we ask exactly for the fields we need. $ids and $n are filled
// from "variables" in the request.
const departuresQuery = `query ($ids: [String], $n: Int) {
  stops(ids: $ids) {
    code
    name
    stoptimesWithoutPatterns(numberOfDepartures: $n) {
      serviceDay
      scheduledDeparture
      realtimeDeparture
      realtime
      headsign
      trip { gtfsId tripHeadsign route { shortName } }
    }
  }
}`

// Departures returns the next perStop departures from each stop.
func (c *Client) Departures(ctx context.Context, stopIDs []string, perStop int) ([]Departure, error) {
	request, err := json.Marshal(map[string]any{
		"query":     departuresQuery,
		"variables": map[string]any{"ids": stopIDs, "n": perStop},
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(request))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("digitransit-subscription-key", c.key)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Digitransit: %w", err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, fmt.Errorf("Digitransit: HTTP %d (check DIGITRANSIT_API_KEY)", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("Digitransit: HTTP %d", resp.StatusCode)
	}

	var answer struct {
		Data struct {
			Stops []*struct {
				Code      string `json:"code"`
				Name      string `json:"name"`
				Stoptimes []struct {
					ServiceDay         int64  `json:"serviceDay"`         // start of the service day, Unix time
					ScheduledDeparture int64  `json:"scheduledDeparture"` // seconds after ServiceDay
					RealtimeDeparture  int64  `json:"realtimeDeparture"`  // seconds after ServiceDay
					Realtime           bool   `json:"realtime"`
					Headsign           string `json:"headsign"`
					Trip               struct {
						GtfsID       string `json:"gtfsId"`
						TripHeadsign string `json:"tripHeadsign"`
						Route        struct {
							ShortName string `json:"shortName"`
						} `json:"route"`
					} `json:"trip"`
				} `json:"stoptimesWithoutPatterns"`
			} `json:"stops"`
		} `json:"data"`
		// GraphQL reports problems here (with HTTP 200).
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return nil, fmt.Errorf("Digitransit: %w", err)
	}
	if len(answer.Errors) > 0 {
		return nil, fmt.Errorf("Digitransit: %s", answer.Errors[0].Message)
	}

	var deps []Departure
	for _, stop := range answer.Data.Stops {
		if stop == nil { // an unknown stop id gives null
			continue
		}
		for _, st := range stop.Stoptimes {
			headsign := st.Headsign
			if headsign == "" {
				headsign = st.Trip.TripHeadsign
			}
			deps = append(deps, Departure{
				Stop:      stop.Code,
				StopName:  stop.Name,
				Line:      st.Trip.Route.ShortName,
				Headsign:  headsign,
				Trip:      st.Trip.GtfsID,
				Scheduled: time.Unix(st.ServiceDay+st.ScheduledDeparture, 0),
				Expected:  time.Unix(st.ServiceDay+st.RealtimeDeparture, 0),
				Realtime:  st.Realtime,
			})
		}
	}
	return deps, nil
}

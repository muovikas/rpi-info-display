// Package elering reads Nord Pool day-ahead electricity prices for Finland
// from Elering's open dashboard API (https://dashboard.elering.ee, free, no
// API key). Elering is the Estonian grid operator; the API also covers Finland.
//
// The API answers:
//
//	{"success": true, "data": {"fi": [{"timestamp": 1792987200, "price": 1.99}, …], "ee": …}}
//
// with one entry per 15 minutes; timestamp is the slot start (Unix seconds)
// and price is in €/MWh without taxes.
package elering

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"time"
)

const defaultBaseURL = "https://dashboard.elering.ee/api/nps/price"

// Client fetches Finnish prices.
type Client struct {
	http    *http.Client
	baseURL string
}

// NewClient returns a Client that uses httpClient for requests.
func NewClient(httpClient *http.Client) *Client {
	return &Client{http: httpClient, baseURL: defaultBaseURL}
}

// Price is the price of one time slot.
type Price struct {
	Start      time.Time
	EuroPerMWh float64
}

// Prices returns the Finnish prices for slots starting between from and to,
// sorted by time.
func (c *Client) Prices(ctx context.Context, from, to time.Time) ([]Price, error) {
	params := url.Values{
		"start": {from.UTC().Format("2006-01-02T15:04:05.000Z")},
		"end":   {to.UTC().Format("2006-01-02T15:04:05.000Z")},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Elering: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Elering: HTTP %d", resp.StatusCode)
	}
	return parse(resp.Body)
}

type response struct {
	Success bool `json:"success"`
	Data    struct {
		FI []struct {
			Timestamp int64   `json:"timestamp"`
			Price     float64 `json:"price"`
		} `json:"fi"`
	} `json:"data"`
}

func parse(r io.Reader) ([]Price, error) {
	var body response
	if err := json.NewDecoder(r).Decode(&body); err != nil {
		return nil, fmt.Errorf("Elering: %w", err)
	}
	if !body.Success {
		return nil, errors.New("Elering: request not successful")
	}
	prices := make([]Price, 0, len(body.Data.FI))
	for _, p := range body.Data.FI {
		prices = append(prices, Price{Start: time.Unix(p.Timestamp, 0).UTC(), EuroPerMWh: p.Price})
	}
	sort.Slice(prices, func(i, j int) bool { return prices[i].Start.Before(prices[j].Start) })
	return prices, nil
}

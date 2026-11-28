// Package rss reads news headlines from RSS feeds, such as Yle's
// (https://yle.fi/rss/uutiset/paauutiset, free, no API key).
//
// Yle's terms of use (https://yle.fi/a/20-10008922) allow showing the
// headlines in your own application; they must not be modified, news
// photos must not be used, and any link must go straight to the story.
package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Headline is one news item.
type Headline struct {
	Title     string    `json:"title"`
	Link      string    `json:"link"`
	Published time.Time `json:"published"`
}

// Fetch reads the headlines of all feeds, in feed order, without duplicates
// (the same story can be in several feeds).
func Fetch(ctx context.Context, client *http.Client, feeds []string) ([]Headline, error) {
	headlines := []Headline{}
	seen := map[string]bool{}
	for _, feed := range feeds {
		items, err := fetchOne(ctx, client, feed)
		if err != nil {
			return nil, err
		}
		for _, h := range items {
			id := h.Link
			if i := strings.IndexByte(id, '?'); i >= 0 {
				id = id[:i] // same story, different "?origin=…" tags
			}
			if !seen[id] {
				seen[id] = true
				headlines = append(headlines, h)
			}
		}
	}
	return headlines, nil
}

func fetchOne(ctx context.Context, client *http.Client, feed string) ([]Headline, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feed, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("RSS: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("RSS %s: HTTP %d", feed, resp.StatusCode)
	}
	return parse(resp.Body)
}

type document struct {
	Items []struct {
		Title   string `xml:"title"`
		Link    string `xml:"link"`
		PubDate string `xml:"pubDate"`
	} `xml:"channel>item"`
}

func parse(r io.Reader) ([]Headline, error) {
	var doc document
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return nil, fmt.Errorf("RSS: %w", err)
	}
	headlines := []Headline{}
	for _, item := range doc.Items {
		title := strings.TrimSpace(item.Title)
		if title == "" {
			continue
		}
		published, _ := time.Parse(time.RFC1123Z, strings.TrimSpace(item.PubDate))
		headlines = append(headlines, Headline{Title: title, Link: strings.TrimSpace(item.Link), Published: published})
	}
	return headlines, nil
}

// Summary is the JSON for GET /api/news. Mirrored in web/src/api/types.ts.
type Summary struct {
	Headlines []Headline `json:"headlines"`
}

package rss

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func feed(items ...string) string {
	return `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel>
<title>Esimerkkiuutiset</title>` + strings.Join(items, "") + `</channel></rss>`
}

func item(title, link, date string) string {
	return fmt.Sprintf(`<item><title>%s</title><link>%s</link>
<description>Ingressi</description><category>Kotimaa</category>
<pubDate>%s</pubDate></item>`, title, link, date)
}

func TestParse(t *testing.T) {
	xml := feed(
		item("Esimerkkiotsikko uutisvirrasta",
			"https://yle.fi/a/74-20253347?origin=rss", "Tue, 27 Oct 2026 05:30:35 +0200"),
		item("  ", "https://yle.fi/a/empty", ""),
		item("Otsikko &amp; toinen", "https://yle.fi/a/2", "not a date"),
	)
	headlines, err := parse(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	if len(headlines) != 2 {
		t.Fatalf("headlines = %+v, want 2 (empty title skipped)", headlines)
	}
	first := headlines[0]
	if first.Title != "Esimerkkiotsikko uutisvirrasta" {
		t.Errorf("title = %q", first.Title)
	}
	if want := time.Date(2026, 10, 27, 3, 30, 35, 0, time.UTC); !first.Published.Equal(want) {
		t.Errorf("published = %v", first.Published)
	}
	if headlines[1].Title != "Otsikko & toinen" || !headlines[1].Published.IsZero() {
		t.Errorf("second = %+v", headlines[1])
	}
}

func TestFetchSeveralFeedsWithoutDuplicates(t *testing.T) {
	bodies := map[string]string{
		"/main": feed(
			item("A", "https://yle.fi/a/1?origin=rss", ""),
			item("B", "https://yle.fi/a/2?origin=rss", "")),
		"/local": feed(
			item("B", "https://yle.fi/a/2?origin=rss-pirkanmaa", ""),
			item("C", "https://yle.fi/a/3", "")),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, bodies[r.URL.Path])
	}))
	defer server.Close()

	headlines, err := Fetch(context.Background(), server.Client(), []string{server.URL + "/main", server.URL + "/local"})
	if err != nil {
		t.Fatal(err)
	}
	titles := []string{}
	for _, h := range headlines {
		titles = append(titles, h.Title)
	}
	if got := strings.Join(titles, ","); got != "A,B,C" {
		t.Errorf("titles = %s, want A,B,C", got)
	}
}

func TestFetchHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer server.Close()
	if _, err := Fetch(context.Background(), server.Client(), []string{server.URL}); err == nil {
		t.Error("expected an error")
	}
}

package scraper

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptrace"
	"time"

	"watari/internal/models"

	"github.com/PuerkitoBio/goquery"
)

type Stats struct {
	At       time.Time     // when the scrape was started
	Duration time.Duration // how long the scrape took
	Connect  time.Duration // dns + tcp + tls setup; 0 on connection reuse
	WarmErr  error         // reason for warm failure
}

type Client struct {
	http *http.Client // reusable http client; go supports pooling
}

func NewClient() *Client {
	return &Client{
		http: &http.Client{Timeout: 8 * time.Second},
	}
}

// Returns all users on a leaderboard
func (client *Client) ScrapeUsers(
	ctx context.Context,
	lb models.Leaderboard,
) ([]*models.User, *Stats, error) {
	connect, warmErr := client.warm(ctx)
	start := time.Now() // non-wall time; no need to convert to site location

	var (
		users []*models.User
		err   error
	)

	if lb == models.MonthlyLeaderboard {
		users, err = client.getMonthlyLeaderboardUsers(ctx)
	} else {
		users, err = client.getGlobalLeaderboardUsers(ctx)
	}

	stats := &Stats{
		At:       start,
		Duration: time.Since(start),
		Connect:  connect,
		WarmErr:  warmErr,
	}
	if err != nil {
		return nil, stats, err
	}

	return users, stats, nil
}

// Opens a pooled connection to the site and returns how long setup took.
// Any response is a success; we only care about the connection.
func (client *Client) warm(ctx context.Context) (time.Duration, error) {
	var (
		getConn time.Time
		connect time.Duration
	)

	trace := &httptrace.ClientTrace{
		GetConn: func(hostPort string) { getConn = time.Now() },
		GotConn: func(gci httptrace.GotConnInfo) {
			if !gci.Reused {
				connect = time.Since(getConn)
			}
		},
	}

	req, err := http.NewRequestWithContext(
		httptrace.WithClientTrace(ctx, trace),
		http.MethodHead,
		models.SiteOrigin,
		nil,
	)
	if err != nil {
		return 0, fmt.Errorf("building warm-up request: %w", err)
	}

	resp, err := client.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("warm-up HEAD %q: %w", models.SiteOrigin, err)
	}
	defer resp.Body.Close() // returns connection to pool

	return connect, nil
}

func (client *Client) get(ctx context.Context, url string) (*goquery.Document, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("building request for %q: %w", url, err)
	}

	resp, err := client.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %q: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %q: status %s", url, resp.Status)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parsing html from %q: %w", url, err)
	}

	return doc, nil
}

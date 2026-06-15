// Package medium is the library behind the medium command: the HTTP client,
// request shaping, and the typed data models for Medium.
//
// All data is fetched from Medium's public RSS feeds — no API key required.
// The Client paces requests, retries transient failures, and returns
// typed Post slices ready for rendering.
package medium

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to Medium.
const DefaultUserAgent = "medium/dev (+https://github.com/tamnd/medium-cli)"

// Host is the site this client talks to, and the host the URI driver in
// domain.go claims.
const Host = "medium.com"

// Config holds constructor parameters for the Client.
type Config struct {
	BaseURL   string        // default "https://medium.com"
	UserAgent string        // default DefaultUserAgent
	Rate      time.Duration // minimum gap between requests; 0 means no pacing
	Retries   int           // retry attempts on 429/5xx
	Timeout   time.Duration // per-request HTTP timeout
}

// DefaultConfig returns sensible production defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://medium.com",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to Medium's RSS feeds over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured by cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// UserPosts fetches recent posts by username via the user RSS feed.
// The @-prefix is added if not already present.
// limit <= 0 returns all items in the feed.
func (c *Client) UserPosts(ctx context.Context, username string, limit int) ([]Post, error) {
	if !strings.HasPrefix(username, "@") {
		username = "@" + username
	}
	u := c.cfg.BaseURL + "/feed/" + username
	return c.fetchFeed(ctx, u, limit)
}

// TagPosts fetches recent posts tagged with tag.
// limit <= 0 returns all items in the feed.
func (c *Client) TagPosts(ctx context.Context, tag string, limit int) ([]Post, error) {
	u := c.cfg.BaseURL + "/feed/tag/" + tag
	return c.fetchFeed(ctx, u, limit)
}

// PubPosts fetches recent posts from a named publication.
// limit <= 0 returns all items in the feed.
func (c *Client) PubPosts(ctx context.Context, publication string, limit int) ([]Post, error) {
	u := c.cfg.BaseURL + "/feed/" + publication
	return c.fetchFeed(ctx, u, limit)
}

// fetchFeed fetches rawURL, parses the RSS, and returns Post records.
func (c *Client) fetchFeed(ctx context.Context, rawURL string, limit int) ([]Post, error) {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}

	var feed rssFeed
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.Strict = false
	if err := dec.Decode(&feed); err != nil {
		return nil, fmt.Errorf("parse feed %s: %w", rawURL, err)
	}

	items := feed.Channel.Items
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}

	out := make([]Post, len(items))
	for i, it := range items {
		out[i] = itemToPost(it, i+1)
	}
	return out, nil
}

// get fetches a URL with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/rss+xml, application/xml;q=0.9, */*;q=0.8")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

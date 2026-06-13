package medium

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeRSS returns a minimal RSS 2.0 document with n identical items.
func fakeRSS(n int) string {
	item := `<item>
  <title><![CDATA[Go Is Great]]></title>
  <link>https://medium.com/p/abc123?source=rss</link>
  <guid isPermaLink="false">https://medium.com/p/abc123?source=rss</guid>
  <category><![CDATA[programming]]></category>
  <category><![CDATA[go]]></category>
  <category><![CDATA[tutorial]]></category>
  <category><![CDATA[extra]]></category>
  <pubDate>Mon, 14 Jun 2024 10:00:00 +0000</pubDate>
  <author>alice@example.com (Alice Smith)</author>
  <description><![CDATA[<img src="x.png"/><p>First paragraph of the post.</p>]]></description>
</item>`
	var sb strings.Builder
	_, _ = sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel>`)
	for i := 0; i < n; i++ {
		_, _ = sb.WriteString(item)
	}
	_, _ = sb.WriteString(`</channel></rss>`)
	return sb.String()
}

func serve(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(body))
	}))
}

func testClient(baseURL string) *Client {
	cfg := DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Rate = 0
	return NewClient(cfg)
}

// TestUserPosts checks field mapping for a user feed.
func TestUserPosts(t *testing.T) {
	ts := serve(fakeRSS(2))
	defer ts.Close()

	c := testClient(ts.URL)
	posts, err := c.UserPosts(context.Background(), "alice", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Fatalf("got %d posts, want 2", len(posts))
	}
	p := posts[0]
	if p.Rank != 1 {
		t.Errorf("Rank = %d, want 1", p.Rank)
	}
	if p.Title != "Go Is Great" {
		t.Errorf("Title = %q", p.Title)
	}
	if p.Author != "Alice Smith" {
		t.Errorf("Author = %q, want Alice Smith", p.Author)
	}
	if p.Tags != "programming, go, tutorial" {
		t.Errorf("Tags = %q, want only first 3", p.Tags)
	}
	if p.Published != "2024-06-14" {
		t.Errorf("Published = %q, want 2024-06-14", p.Published)
	}
	if strings.HasSuffix(p.URL, "?source=rss") {
		t.Errorf("URL still has query string: %s", p.URL)
	}
	if p.URL != "https://medium.com/p/abc123" {
		t.Errorf("URL = %q", p.URL)
	}
}

// TestTagPostsURL checks that TagPosts calls the correct feed path.
func TestTagPostsURL(t *testing.T) {
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(fakeRSS(1)))
	}))
	defer ts.Close()

	c := testClient(ts.URL)
	_, err := c.TagPosts(context.Background(), "python", 0)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/feed/tag/python" {
		t.Errorf("path = %q, want /feed/tag/python", gotPath)
	}
}

// TestPubPostsURL checks that PubPosts calls the correct feed path.
func TestPubPostsURL(t *testing.T) {
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(fakeRSS(1)))
	}))
	defer ts.Close()

	c := testClient(ts.URL)
	_, err := c.PubPosts(context.Background(), "towards-data-science", 0)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/feed/towards-data-science" {
		t.Errorf("path = %q, want /feed/towards-data-science", gotPath)
	}
}

// TestRetriesOn503 verifies the client retries on 503 then succeeds.
func TestRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(fakeRSS(1)))
	}))
	defer ts.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClient(cfg)

	start := time.Now()
	posts, err := c.TagPosts(context.Background(), "go", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Errorf("got %d posts, want 1", len(posts))
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

// TestStripHTML verifies tag removal and entity unescaping.
func TestStripHTML(t *testing.T) {
	cases := []struct{ in, want string }{
		{`<p>Hello <b>world</b></p>`, "Hello world"},
		{`<img src="x"/><p>text</p>`, "text"},
		{`&amp; &lt; &gt; &quot; &#39;`, `& < > " '`},
		{"no tags", "no tags"},
	}
	for _, tc := range cases {
		got := stripHTML(tc.in)
		if got != tc.want {
			t.Errorf("stripHTML(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestParseAuthor verifies name extraction from parentheses.
func TestParseAuthor(t *testing.T) {
	cases := []struct{ in, want string }{
		{"foo@bar.com (Alice Smith)", "Alice Smith"},
		{"  (Bob Jones)  ", "Bob Jones"},
		{"plainname", "plainname"},
		{"", ""},
	}
	for _, tc := range cases {
		got := parseAuthor(tc.in)
		if got != tc.want {
			t.Errorf("parseAuthor(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestExcerpt verifies truncation at 150 runes.
func TestExcerpt(t *testing.T) {
	short := "Hello world"
	if got := excerpt("<p>"+short+"</p>", 150); got != short {
		t.Errorf("short excerpt = %q, want %q", got, short)
	}

	long := strings.Repeat("a", 200)
	got := excerpt("<p>"+long+"</p>", 150)
	rs := []rune(got)
	// 150 chars + "…" = 151 runes
	if len(rs) != 151 {
		t.Errorf("truncated excerpt len = %d, want 151", len(rs))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("truncated excerpt missing ellipsis: %q", got)
	}
}

// TestLimit verifies that limit truncates the feed.
func TestLimit(t *testing.T) {
	ts := serve(fakeRSS(10))
	defer ts.Close()

	c := testClient(ts.URL)
	posts, err := c.TagPosts(context.Background(), "go", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 3 {
		t.Errorf("got %d posts with limit 3, want 3", len(posts))
	}
}

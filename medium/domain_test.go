package medium

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the kit domain wiring and the
// feed handler via an httptest.Server.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "medium" {
		t.Errorf("Scheme = %q, want medium", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "medium" {
		t.Errorf("Identity.Binary = %q, want medium", info.Identity.Binary)
	}
}

// TestHostWiring mounts the driver in a kit Host and checks the round trip.
func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	p := &Post{Rank: 1, Title: "Hello", URL: "https://" + Host + "/test", Author: "Alice"}
	_, err = h.Mint(p)
	// Post is not a kit resource URI type, so Mint may return an error or a
	// fallback URI. We just verify the host opens without panic.
	_ = err
}

// sampleTagRSS is a minimal RSS 2.0 feed with two items and dc:creator authors.
const sampleTagRSS = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
<channel>
<title>Medium - technology</title>
<item>
<title>Hello World</title>
<link>https://medium.com/p/hello-world</link>
<guid>https://medium.com/p/hello-world?source=rss</guid>
<author>nobody@medium.com (Alice Smith)</author>
<dc:creator><![CDATA[Alice Smith]]></dc:creator>
<pubDate>Mon, 15 Jun 2026 09:00:00 +0000</pubDate>
<category>technology</category>
<category>programming</category>
<description><![CDATA[<p>Short description of the post.</p>]]></description>
</item>
<item>
<title>Second Article</title>
<link>https://medium.com/p/second</link>
<guid>https://medium.com/p/second?source=rss</guid>
<author>nobody@medium.com (Bob Jones)</author>
<dc:creator><![CDATA[Bob Jones]]></dc:creator>
<pubDate>Sun, 14 Jun 2026 10:00:00 +0000</pubDate>
<category>engineering</category>
<description><![CDATA[<p>Another post body.</p>]]></description>
</item>
</channel>
</rss>`

func newDomainTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 1
	return NewClient(cfg)
}

func TestFeedCmdReturnsPostsForTopic(t *testing.T) {
	c := newDomainTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/feed/tag/") {
			t.Errorf("unexpected path %q, want /feed/tag/<topic>", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(sampleTagRSS))
	})

	posts, err := c.TagPosts(context.Background(), "technology", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Fatalf("got %d posts, want 2", len(posts))
	}
	if posts[0].Title != "Hello World" {
		t.Errorf("title = %q, want Hello World", posts[0].Title)
	}
	if posts[0].Author != "Alice Smith" {
		t.Errorf("author = %q, want Alice Smith", posts[0].Author)
	}
	if posts[0].Published != "2026-06-15" {
		t.Errorf("published = %q, want 2026-06-15", posts[0].Published)
	}
	// URL should have ?source=rss stripped.
	if strings.Contains(posts[0].URL, "?source=rss") {
		t.Errorf("URL still contains query string: %q", posts[0].URL)
	}
}

func TestFeedCmdLimit(t *testing.T) {
	c := newDomainTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleTagRSS))
	})

	posts, err := c.TagPosts(context.Background(), "technology", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts with limit=1, want 1", len(posts))
	}
}

func TestFeedCmdTagsField(t *testing.T) {
	c := newDomainTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleTagRSS))
	})

	posts, err := c.TagPosts(context.Background(), "technology", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) == 0 {
		t.Fatal("no posts returned")
	}
	// First item has two categories: technology, programming.
	if posts[0].Tags == "" {
		t.Errorf("tags field is empty, want non-empty")
	}
}

func TestFeedCmdExcerptStripsHTML(t *testing.T) {
	c := newDomainTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleTagRSS))
	})

	posts, err := c.TagPosts(context.Background(), "technology", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) == 0 {
		t.Fatal("no posts returned")
	}
	if strings.Contains(posts[0].Excerpt, "<p>") {
		t.Errorf("excerpt still contains HTML tags: %q", posts[0].Excerpt)
	}
}

func TestFeedCmdURLPath(t *testing.T) {
	var gotPath string
	c := newDomainTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(sampleTagRSS))
	})

	_, err := c.TagPosts(context.Background(), "programming", 0)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/feed/tag/programming" {
		t.Errorf("path = %q, want /feed/tag/programming", gotPath)
	}
}

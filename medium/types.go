package medium

import (
	"encoding/xml"
	"strings"
	"time"
)

// Post is the record emitted for user, tag, and pub feed items.
type Post struct {
	Rank      int    `json:"rank"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Tags      string `json:"tags"`
	Published string `json:"published"`
	Excerpt   string `json:"excerpt"`
	URL       string `json:"url"`
}

// Tag is the record emitted by the top command.
type Tag struct {
	Rank int    `json:"rank"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ─── XML wire types ──────────────────────────────────────────────────────────

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	XMLName xml.Name  `xml:"channel"`
	Items   []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	GUID        string   `xml:"guid"`
	Categories  []string `xml:"category"`
	PubDate     string   `xml:"pubDate"`
	Author      string   `xml:"author"`
	Description string   `xml:"description"`
}

// ─── conversion helpers ───────────────────────────────────────────────────────

// parseAuthor extracts the display name from "email@domain.com (Display Name)".
// If no parentheses are found, the trimmed input is returned unchanged.
func parseAuthor(s string) string {
	s = strings.TrimSpace(s)
	i := strings.Index(s, "(")
	j := strings.LastIndex(s, ")")
	if i >= 0 && j > i {
		return strings.TrimSpace(s[i+1 : j])
	}
	return s
}

// stripHTML removes all HTML tags from s using a rune scanner and unescapes
// the five standard HTML entities.
func stripHTML(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	out := b.String()
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	out = strings.ReplaceAll(out, "&quot;", `"`)
	out = strings.ReplaceAll(out, "&#39;", "'")
	out = strings.ReplaceAll(out, "&apos;", "'")
	return strings.TrimSpace(out)
}

// excerpt strips HTML and returns the first maxRunes runes, appending "…" if truncated.
func excerpt(html string, maxRunes int) string {
	plain := stripHTML(html)
	rs := []rune(plain)
	if len(rs) <= maxRunes {
		return plain
	}
	return string(rs[:maxRunes]) + "…"
}

// cleanURL strips the query string from a Medium URL (removes ?source=rss etc.).
func cleanURL(raw string) string {
	if i := strings.Index(raw, "?"); i >= 0 {
		return raw[:i]
	}
	return raw
}

// parsePubDate parses an RSS pubDate string into "YYYY-MM-DD".
// It tries RFC1123Z first, then RFC1123, and falls back to the raw string.
func parsePubDate(s string) string {
	s = strings.TrimSpace(s)
	t, err := time.Parse(time.RFC1123Z, s)
	if err != nil {
		t, err = time.Parse(time.RFC1123, s)
	}
	if err != nil {
		return s
	}
	return t.UTC().Format("2006-01-02")
}

// itemToPost converts a wire rssItem to a Post with the given 1-based rank.
func itemToPost(it rssItem, rank int) Post {
	u := cleanURL(it.GUID)
	if u == "" {
		u = cleanURL(it.Link)
	}

	cats := it.Categories
	if len(cats) > 3 {
		cats = cats[:3]
	}

	return Post{
		Rank:      rank,
		Title:     strings.TrimSpace(it.Title),
		Author:    parseAuthor(it.Author),
		Tags:      strings.Join(cats, ", "),
		Published: parsePubDate(it.PubDate),
		Excerpt:   excerpt(it.Description, 150),
		URL:       u,
	}
}

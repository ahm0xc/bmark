package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// Meta is what we auto-generate for a bookmark from its page.
type Meta struct {
	Title       string
	Description string
}

// fetchMeta downloads the page at url and extracts its title and description.
func fetchMeta(url string) (Meta, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return Meta{}, err
	}
	// Some sites refuse Go's default user agent.
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; bmark)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Meta{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return Meta{}, fmt.Errorf("server answered %s", resp.Status)
	}
	// The head is all we need; don't download huge pages in full.
	return parseMeta(io.LimitReader(resp.Body, 1<<20)), nil
}

// parseMeta reads the <head> of an HTML document. The title comes from
// <title>, falling back to og:title; the description from the description
// meta tag, falling back to og:description.
func parseMeta(r io.Reader) Meta {
	var title, desc, ogTitle, ogDesc string
	z := html.NewTokenizer(r)
loop:
	for {
		switch z.Next() {
		case html.ErrorToken:
			break loop
		case html.EndTagToken:
			if t := z.Token(); t.Data == "head" {
				break loop
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			switch t.Data {
			case "body":
				break loop
			case "title":
				if title == "" && z.Next() == html.TextToken {
					title = z.Token().Data
				}
			case "meta":
				var key, content string
				for _, a := range t.Attr {
					switch strings.ToLower(a.Key) {
					case "name", "property":
						key = strings.ToLower(a.Val)
					case "content":
						content = a.Val
					}
				}
				switch key {
				case "description":
					desc = content
				case "og:title":
					ogTitle = content
				case "og:description":
					ogDesc = content
				}
			}
		}
	}
	if title == "" {
		title = ogTitle
	}
	if desc == "" {
		desc = ogDesc
	}
	return Meta{Title: clean(title), Description: clean(desc)}
}

// clean collapses runs of whitespace (including newlines) into single spaces.
func clean(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

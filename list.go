package main

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/term"
)

const (
	bold  = "\x1b[1m"
	dim   = "\x1b[2m"
	reset = "\x1b[0m"
)

// printTable writes one line per bookmark: ID, TITLE, DOMAIN, ADDED.
// width is the terminal width (0 = unlimited, titles are not truncated);
// color turns on ANSI styling.
func printTable(w io.Writer, bookmarks []Bookmark, now time.Time, width int, color bool) {
	type row struct{ id, title, domain, added string }
	rows := make([]row, len(bookmarks))
	idW, titleW, domainW, addedW := len("ID"), len("TITLE"), len("DOMAIN"), len("ADDED")
	for i, b := range bookmarks {
		title := b.Title
		if title == "" {
			title = "—"
		}
		r := row{strconv.Itoa(b.ID), title, domain(b.URL), age(now, b.AddedAt)}
		rows[i] = r
		idW = max(idW, len(r.id))
		titleW = max(titleW, utf8.RuneCountInString(r.title))
		domainW = max(domainW, utf8.RuneCountInString(r.domain))
		addedW = max(addedW, len(r.added))
	}
	// Shrink the title column so each row fits on one terminal line.
	const gap = "  "
	if width > 0 {
		room := width - idW - domainW - addedW - 3*len(gap)
		titleW = max(min(titleW, room), 10)
	}

	line := func(id, title, domain, added, style string) {
		s := fmt.Sprintf("%*s%s%s%s%s%s%s", idW, id, gap, pad(truncate(title, titleW), titleW),
			gap, pad(domain, domainW), gap, added)
		if color && style != "" {
			s = style + s + reset
		}
		fmt.Fprintln(w, s)
	}
	line("ID", "TITLE", "DOMAIN", "ADDED", bold)
	for _, r := range rows {
		if !color {
			line(r.id, r.title, r.domain, r.added, "")
			continue
		}
		// Title at full strength, the rest dimmed.
		fmt.Fprintf(w, "%s%*s%s%s%s%s%s%s%s%s%s\n", dim, idW, r.id, reset, gap,
			pad(truncate(r.title, titleW), titleW), gap, dim, pad(r.domain, domainW), gap, r.added, reset)
	}
}

// printDetail writes everything we know about one bookmark.
func printDetail(w io.Writer, b Bookmark, now time.Time, color bool) {
	title := b.Title
	if title == "" {
		title = domain(b.URL)
	}
	if color {
		title = bold + title + reset
	}
	fmt.Fprintf(w, "[%d] %s\n%s\n", b.ID, title, b.URL)
	if b.Description != "" {
		fmt.Fprintf(w, "\n%s\n", b.Description)
	}
	if b.Note != "" {
		fmt.Fprintf(w, "\nNote: %s\n", b.Note)
	}
	fmt.Fprintf(w, "\nAdded %s (%s)\n", b.AddedAt.Local().Format("2 Jan 2006 15:04"), age(now, b.AddedAt))
}

// stdoutStyle reports the terminal width and whether to use color.
// Piped output gets neither truncation nor color.
func stdoutStyle() (width int, color bool) {
	fd := int(os.Stdout.Fd())
	if !term.IsTerminal(fd) {
		return 0, false
	}
	width, _, err := term.GetSize(fd)
	if err != nil {
		width = 80
	}
	return width, os.Getenv("NO_COLOR") == ""
}

func domain(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	return strings.TrimPrefix(u.Host, "www.")
}

func age(now, t time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
	return t.Local().Format("2 Jan 2006")
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

func pad(s string, n int) string {
	return s + strings.Repeat(" ", max(n-utf8.RuneCountInString(s), 0))
}

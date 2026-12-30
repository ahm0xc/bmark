package main

import (
	"strings"
	"testing"
	"time"
)

func TestPrintTable(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	bs := []Bookmark{
		{ID: 1, URL: "https://www.go.dev/doc", Title: "The Go Programming Language", AddedAt: now.Add(-48 * time.Hour)},
		{ID: 12, URL: "https://github.com", AddedAt: now.Add(-5 * time.Minute)},
	}
	var sb strings.Builder
	printTable(&sb, bs, now, 40, false)
	want := "" +
		"ID  TITLE             DOMAIN      ADDED\n" +
		" 1  The Go Programm…  go.dev      2d ago\n" +
		"12  —                 github.com  5m ago\n"
	if sb.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", sb.String(), want)
	}
}

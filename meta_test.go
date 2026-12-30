package main

import (
	"strings"
	"testing"
)

func TestParseMeta(t *testing.T) {
	tests := []struct {
		name, html string
		want       Meta
	}{
		{
			"title and description",
			`<html><head><title>
				Hello &amp; World </title>
				<meta name="description" content="A  page.">
				<meta property="og:title" content="OG"></head><body><title>no</title></body></html>`,
			Meta{"Hello & World", "A page."},
		},
		{
			"open graph fallback",
			`<head><meta property="og:title" content="OG Title"><meta property="og:description" content="OG Desc"></head>`,
			Meta{"OG Title", "OG Desc"},
		},
		{
			"body is ignored",
			`<html><body><svg><title>icon</title></svg><meta name="description" content="x"></body></html>`,
			Meta{},
		},
		{"not html", `{"a":1}`, Meta{}},
	}
	for _, tt := range tests {
		if got := parseMeta(strings.NewReader(tt.html)); got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

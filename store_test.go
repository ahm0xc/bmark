package main

import "testing"

func TestSearch(t *testing.T) {
	s := &Store{Bookmarks: []Bookmark{
		{ID: 1, URL: "https://go.dev/doc", Title: "The Go Programming Language"},
		{ID: 2, URL: "https://chainos.run", Title: "ChainOS", Description: "Workflow automation, self-hosted"},
		{ID: 3, URL: "https://github.com/golang/go", Note: "compiler source"},
	}}
	tests := []struct {
		query string
		want  []int
	}{
		{"go", []int{1, 3}},          // title and URL
		{"WORKFLOW", []int{2}},       // case is ignored
		{"hosted chainos", []int{2}}, // every word, any order, any field
		{"compiler", []int{3}},       // the note
		{"go workflow", nil},         // no bookmark has both
		{"  programming   language ", []int{1}},
	}
	for _, tt := range tests {
		var got []int
		for _, b := range s.Search(tt.query) {
			got = append(got, b.ID)
		}
		if len(got) != len(tt.want) {
			t.Errorf("Search(%q) = %v, want %v", tt.query, got, tt.want)
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("Search(%q) = %v, want %v", tt.query, got, tt.want)
				break
			}
		}
	}
}

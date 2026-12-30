package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Bookmark struct {
	ID          int       `json:"id"`
	URL         string    `json:"url"`
	Title       string    `json:"title,omitempty"`
	Description string    `json:"description,omitempty"`
	Note        string    `json:"note,omitempty"` // the user's own words
	AddedAt     time.Time `json:"added_at"`
}

// Store is the whole bookmark collection, kept in a single JSON file.
type Store struct {
	NextID    int        `json:"next_id"`
	Bookmarks []Bookmark `json:"bookmarks"`
}

// storePath returns the bookmarks file location: $BMARK_FILE if set,
// otherwise ~/.config/bmark/bookmarks.json.
func storePath() (string, error) {
	if p := os.Getenv("BMARK_FILE"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot find home directory: %w", err)
	}
	return filepath.Join(home, ".config", "bmark", "bookmarks.json"), nil
}

func loadStore(path string) (*Store, error) {
	s := &Store{NextID: 1}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("%s is not a valid bookmarks file: %w", path, err)
	}
	return s, nil
}

// Save writes the store to a temp file and renames it into place, so a
// crash mid-write cannot leave a truncated bookmarks file.
func (s *Store) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'))
}

// writeFileAtomic writes to a temp file and renames it into place.
func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Add appends a bookmark and returns a pointer to it inside the store.
func (s *Store) Add(raw string) (*Bookmark, error) {
	raw = withScheme(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("%q is not a full URL (expected something like https://example.com)", raw)
	}
	for _, b := range s.Bookmarks {
		if b.URL == raw {
			return nil, fmt.Errorf("already bookmarked as [%d]", b.ID)
		}
	}
	b := Bookmark{ID: s.NextID, URL: raw, AddedAt: time.Now().UTC().Truncate(time.Second)}
	s.NextID++
	s.Bookmarks = append(s.Bookmarks, b)
	return &s.Bookmarks[len(s.Bookmarks)-1], nil
}

// find returns the index of the bookmark matching target (an id or a URL).
func (s *Store) find(target string) (int, error) {
	id, idErr := strconv.Atoi(target)
	u := withScheme(target)
	for i, b := range s.Bookmarks {
		if (idErr == nil && b.ID == id) || b.URL == u {
			return i, nil
		}
	}
	return 0, fmt.Errorf("no bookmark matches %q", target)
}

func (s *Store) Get(target string) (Bookmark, error) {
	i, err := s.find(target)
	if err != nil {
		return Bookmark{}, err
	}
	return s.Bookmarks[i], nil
}

// Search returns the bookmarks that contain every word of query in their
// title, description, note or URL, ignoring case, in the order they were added.
func (s *Store) Search(query string) []Bookmark {
	words := strings.Fields(strings.ToLower(query))
	var out []Bookmark
	for _, b := range s.Bookmarks {
		if containsAll(strings.ToLower(b.searchText()), words) {
			out = append(out, b)
		}
	}
	return out
}

// searchText is the text of a bookmark that Search looks through.
func (b Bookmark) searchText() string {
	return b.Title + "\n" + b.Description + "\n" + b.Note + "\n" + b.URL
}

func containsAll(text string, words []string) bool {
	for _, w := range words {
		if !strings.Contains(text, w) {
			return false
		}
	}
	return true
}

// SetNote replaces a bookmark's note; an empty note removes it.
func (s *Store) SetNote(target, note string) (Bookmark, error) {
	i, err := s.find(target)
	if err != nil {
		return Bookmark{}, err
	}
	s.Bookmarks[i].Note = strings.TrimSpace(note)
	return s.Bookmarks[i], nil
}

func (s *Store) Remove(target string) (Bookmark, error) {
	i, err := s.find(target)
	if err != nil {
		return Bookmark{}, err
	}
	b := s.Bookmarks[i]
	s.Bookmarks = append(s.Bookmarks[:i], s.Bookmarks[i+1:]...)
	return b, nil
}

// withScheme assumes https when no scheme is given (chainos.run, localhost:3000).
func withScheme(raw string) string {
	if strings.Contains(raw, "://") {
		return raw
	}
	return "https://" + raw
}

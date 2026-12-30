package main

import (
	"fmt"
	"os"
	"time"
)

const usage = `bmark - save bookmarks locally

Usage:
  bmark add <url>          save a URL
  bmark rm <id|url>        remove a bookmark by its id or URL (also: remove)
  bmark list               show saved bookmarks as a table (also: ls)
  bmark show <id|url>      show one bookmark in full
  bmark config             show settings
  bmark config auto-meta on|off
                           fetch each new bookmark's title and description
                           from its page when adding (default: on)
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "bmark:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}

	cmd, rest := args[0], args[1:]
	switch cmd {
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	case "add", "remove", "rm", "list", "ls", "show", "config":
	default:
		return fmt.Errorf("unknown command %q (run 'bmark help')", cmd)
	}

	path, err := storePath()
	if err != nil {
		return err
	}
	if cmd == "config" {
		return runConfig(configPath(path), rest)
	}
	store, err := loadStore(path)
	if err != nil {
		return err
	}

	switch cmd {
	case "add":
		if len(rest) != 1 {
			return fmt.Errorf("usage: bmark add <url>")
		}
		b, err := store.Add(rest[0])
		if err != nil {
			return err
		}
		cfg, err := loadConfig(configPath(path))
		if err != nil {
			return err
		}
		if cfg.AutoMeta {
			// A page we can't read shouldn't stop the bookmark being saved.
			if m, err := fetchMeta(b.URL); err != nil {
				fmt.Fprintln(os.Stderr, "bmark: could not fetch title and description:", err)
			} else {
				b.Title, b.Description = m.Title, m.Description
			}
		}
		if err := store.Save(path); err != nil {
			return err
		}
		fmt.Printf("Added [%d] %s\n", b.ID, b.URL)
		printMeta("    ", *b)

	case "remove", "rm":
		if len(rest) != 1 {
			return fmt.Errorf("usage: bmark rm <id|url>")
		}
		b, err := store.Remove(rest[0])
		if err != nil {
			return err
		}
		if err := store.Save(path); err != nil {
			return err
		}
		fmt.Printf("Removed [%d] %s\n", b.ID, b.URL)

	case "list", "ls":
		if len(store.Bookmarks) == 0 {
			fmt.Println("No bookmarks yet. Add one with: bmark add <url>")
			return nil
		}
		width, color := stdoutStyle()
		printTable(os.Stdout, store.Bookmarks, time.Now(), width, color)

	case "show":
		if len(rest) != 1 {
			return fmt.Errorf("usage: bmark show <id|url>")
		}
		b, err := store.Get(rest[0])
		if err != nil {
			return err
		}
		_, color := stdoutStyle()
		printDetail(os.Stdout, b, time.Now(), color)
	}
	return nil
}

// printMeta prints a bookmark's title and description, if it has them.
func printMeta(indent string, b Bookmark) {
	if b.Title != "" {
		fmt.Println(indent + b.Title)
	}
	if b.Description != "" {
		fmt.Println(indent + b.Description)
	}
}

package main

import (
	"fmt"
	"os"
	"strconv"
)

const usage = `bmark - save bookmarks locally

Usage:
  bmark add <url>          save a URL
  bmark rm <id|url>        remove a bookmark by its id or URL (also: remove)
  bmark list               show saved bookmarks (also: ls)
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
	case "add", "remove", "rm", "list", "ls":
	default:
		return fmt.Errorf("unknown command %q (run 'bmark help')", cmd)
	}

	path, err := storePath()
	if err != nil {
		return err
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
		if err := store.Save(path); err != nil {
			return err
		}
		fmt.Printf("Added [%d] %s\n", b.ID, b.URL)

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
		width := len(strconv.Itoa(store.NextID - 1))
		for _, b := range store.Bookmarks {
			fmt.Printf("%*d  %s\n", width, b.ID, b.URL)
		}
	}
	return nil
}

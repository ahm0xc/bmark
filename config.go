package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Config holds user settings, stored in config.json next to the bookmarks file.
type Config struct {
	AutoMeta bool `json:"auto_meta"`
}

func configPath(storePath string) string {
	return filepath.Join(filepath.Dir(storePath), "config.json")
}

func loadConfig(path string) (*Config, error) {
	c := &Config{AutoMeta: true} // defaults
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("%s is not a valid config file: %w", path, err)
	}
	return c, nil
}

func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'))
}

// runConfig handles: bmark config [auto-meta [on|off]]
func runConfig(path string, args []string) error {
	cfg, err := loadConfig(path)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		fmt.Printf("auto-meta  %s\n", onOff(cfg.AutoMeta))
		return nil
	}
	if args[0] != "auto-meta" || len(args) > 2 {
		return fmt.Errorf("usage: bmark config [auto-meta [on|off]]")
	}
	if len(args) == 1 {
		fmt.Println(onOff(cfg.AutoMeta))
		return nil
	}
	switch args[1] {
	case "on", "true":
		cfg.AutoMeta = true
	case "off", "false":
		cfg.AutoMeta = false
	default:
		return fmt.Errorf("auto-meta must be on or off, not %q", args[1])
	}
	if err := cfg.Save(path); err != nil {
		return err
	}
	fmt.Printf("auto-meta is now %s\n", onOff(cfg.AutoMeta))
	return nil
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

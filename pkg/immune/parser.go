package immune

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ParseEntries reads all YAML-like journal files from a directory and parses them.
func ParseEntries(dir string) ([]Entry, error) {
	entries := []Entry{}

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading journal directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		name := file.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}

		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading file %s: %w", path, err)
		}

		entry, err := parseEntry(string(data))
		if err != nil {
			return nil, fmt.Errorf("parsing file %s: %w", path, err)
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// parseEntry parses a single journal entry from simple YAML-like text.
func parseEntry(text string) (Entry, error) {
	var entry Entry
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "date":
			t, err := time.Parse("2006-01-02", value)
			if err != nil {
				return entry, fmt.Errorf("invalid date %q: %w", value, err)
			}
			entry.Date = t
		case "trigger":
			entry.Trigger = value
		case "response_type":
			entry.ResponseType = value
		case "intensity":
			v, err := strconv.Atoi(value)
			if err != nil {
				return entry, fmt.Errorf("invalid intensity %q: %w", value, err)
			}
			entry.Intensity = v
		case "duration_minutes":
			v, err := strconv.Atoi(value)
			if err != nil {
				return entry, fmt.Errorf("invalid duration_minutes %q: %w", value, err)
			}
			entry.DurationMinutes = v
		case "coping_tool":
			entry.CopingTool = value
		case "outcome":
			entry.Outcome = value
		}
	}

	if entry.Date.IsZero() {
		return entry, fmt.Errorf("missing date")
	}
	if entry.Trigger == "" {
		return entry, fmt.Errorf("missing trigger")
	}
	if entry.ResponseType == "" {
		return entry, fmt.Errorf("missing response_type")
	}
	if entry.CopingTool == "" {
		return entry, fmt.Errorf("missing coping_tool")
	}
	if entry.Outcome == "" {
		return entry, fmt.Errorf("missing outcome")
	}

	return entry, nil
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type HostEntry struct {
	Names    []string
	Hostname string
	User     string
	Source   string
}

func (h HostEntry) DisplayName() string {
	return strings.Join(h.Names, ", ")
}

func parseSSHConfig(path string, visited map[string]bool) ([]HostEntry, error) {
	path = expandHome(path)
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	if visited[absPath] {
		return nil, nil
	}
	visited[absPath] = true

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, nil // Or return an error if it's the main config
	}

	file, err := os.Open(absPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var entries []HostEntry
	var currentEntry *HostEntry

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		key := strings.ToLower(parts[0])
		value := strings.Join(parts[1:], " ")

		switch key {
		case "include":
			// Handle Include (can have multiple patterns)
			for _, pattern := range parts[1:] {
				includePath := expandHome(pattern)
				if !filepath.IsAbs(includePath) {
					// Relative to the directory of the current file
					includePath = filepath.Join(filepath.Dir(absPath), includePath)
				}

				matches, err := filepath.Glob(includePath)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error matching glob %s: %v\n", includePath, err)
					continue
				}

				for _, match := range matches {
					includedEntries, err := parseSSHConfig(match, visited)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error parsing included file %s: %v\n", match, err)
						continue
					}
					entries = append(entries, includedEntries...)
				}
			}

		case "host":
			// If we were building an entry, save it
			if currentEntry != nil {
				entries = append(entries, *currentEntry)
			}
			// Start new entry
			// Skip 'Host *' as it's usually a catch-all for settings
			if value == "*" {
				currentEntry = nil
				continue
			}
			currentEntry = &HostEntry{
				Names:  parts[1:],
				Source: absPath,
			}

		case "hostname":
			if currentEntry != nil {
				currentEntry.Hostname = value
			}
		case "user":
			if currentEntry != nil {
				currentEntry.User = value
			}
		}
	}

	if currentEntry != nil {
		entries = append(entries, *currentEntry)
	}

	return entries, scanner.Err()
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(os.Getenv("HOME"), path[2:])
	}
	if path == "~" {
		return os.Getenv("HOME")
	}
	return path
}

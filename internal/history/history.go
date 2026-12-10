// Package history persists recent search queries in most-recent-first order.
package history

import (
	"os"
	"path/filepath"
	"strings"
)

const MaxEntries = 1000

// Load returns recorded search queries from newest to oldest.
// A missing history file returns an empty slice and no error.
func Load(path string) ([]string, error) {
	return load(path, MaxEntries)
}

func load(path string, limit int) ([]string, error) {
	if path == "" || limit <= 0 {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var entries []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.ContainsRune(line, 0) || seen[line] {
			continue
		}
		seen[line] = true
		entries = append(entries, line)
		if len(entries) >= limit {
			break
		}
	}
	return entries, nil
}

// Record moves query to the top of the history file, removing duplicates and
// capping the number of stored entries.
func Record(path, query string) error {
	return record(path, query, MaxEntries)
}

func record(path, query string, limit int) error {
	if path == "" || limit <= 0 || query == "" || strings.ContainsAny(query, "\r\n\x00") {
		return nil
	}
	existing, err := load(path, limit)
	if err != nil {
		return err
	}
	entries := make([]string, 0, min(len(existing)+1, limit))
	entries = append(entries, query)
	for _, item := range existing {
		if item == query {
			continue
		}
		if len(entries) >= limit {
			break
		}
		entries = append(entries, item)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".history-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tmpPath)
		}
	}()
	content := strings.Join(entries, "\n") + "\n"
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// Package marks provides a local, file-backed set of "marked" pull requests.
//
// It lets the user flag several PRs across sections and then act on them in
// bulk (open in browser, copy URLs). State is persisted to
// $XDG_STATE_HOME/gh-dash/marks (one "repo#number\turl" entry per line) so it
// survives restarts. It is purely local and never touches GitHub.
package marks

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

var (
	mu     sync.Mutex
	items  map[string]string // id ("owner/repo#123") -> url
	loaded bool
)

// statePath returns the marks file path, creating its parent directory.
func statePath() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	dir = filepath.Join(dir, "gh-dash")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "marks"), nil
}

// ensureLoaded lazily reads the marks file into memory. Caller must hold mu.
func ensureLoaded() {
	if loaded {
		return
	}
	loaded = true
	items = make(map[string]string)

	path, err := statePath()
	if err != nil {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		id, url, _ := strings.Cut(line, "\t")
		items[id] = url
	}
}

// sortedIDs returns marked ids in a stable order. Caller must hold mu.
func sortedIDs() []string {
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// save writes the in-memory set back to disk atomically. Caller must hold mu.
func save() {
	path, err := statePath()
	if err != nil {
		return
	}
	var b strings.Builder
	for _, id := range sortedIDs() {
		b.WriteString(id)
		b.WriteByte('\t')
		b.WriteString(items[id])
		b.WriteByte('\n')
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}

// IsMarked reports whether the given PR id is currently marked.
func IsMarked(id string) bool {
	mu.Lock()
	defer mu.Unlock()
	ensureLoaded()
	_, ok := items[id]
	return ok
}

// Toggle flips the marked state of id and returns whether it is now marked.
func Toggle(id, url string) bool {
	mu.Lock()
	defer mu.Unlock()
	ensureLoaded()
	if _, ok := items[id]; ok {
		delete(items, id)
		save()
		return false
	}
	items[id] = url
	save()
	return true
}

// URLs returns the URLs of all marked PRs, in stable order.
func URLs() []string {
	mu.Lock()
	defer mu.Unlock()
	ensureLoaded()
	urls := make([]string, 0, len(items))
	for _, id := range sortedIDs() {
		if u := items[id]; u != "" {
			urls = append(urls, u)
		}
	}
	return urls
}

// Count returns the number of marked PRs.
func Count() int {
	mu.Lock()
	defer mu.Unlock()
	ensureLoaded()
	return len(items)
}

// Clear removes all marks.
func Clear() {
	mu.Lock()
	defer mu.Unlock()
	ensureLoaded()
	items = make(map[string]string)
	save()
}

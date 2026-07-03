package marks

import (
	"os"
	"path/filepath"
	"testing"
)

// reset points the store at a fresh temp dir and clears in-memory state so
// each test is isolated.
func reset(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	mu.Lock()
	items = nil
	loaded = false
	mu.Unlock()
}

func TestToggleAndIsMarked(t *testing.T) {
	reset(t)

	id := "owner/repo#1"
	url := "https://github.com/owner/repo/pull/1"

	if IsMarked(id) {
		t.Fatalf("expected %s to start unmarked", id)
	}
	if got := Toggle(id, url); !got {
		t.Fatalf("Toggle should return true when marking")
	}
	if !IsMarked(id) {
		t.Fatalf("expected %s to be marked after Toggle", id)
	}
	if Count() != 1 {
		t.Fatalf("expected Count 1, got %d", Count())
	}
	if got := Toggle(id, url); got {
		t.Fatalf("Toggle should return false when unmarking")
	}
	if IsMarked(id) {
		t.Fatalf("expected %s unmarked after second Toggle", id)
	}
}

func TestURLsSortedAndClear(t *testing.T) {
	reset(t)

	Toggle("owner/repo#2", "https://github.com/owner/repo/pull/2")
	Toggle("owner/repo#10", "https://github.com/owner/repo/pull/10")

	urls := URLs()
	if len(urls) != 2 {
		t.Fatalf("expected 2 urls, got %d", len(urls))
	}
	// stable (lexical id) order: #10 sorts before #2
	if urls[0] != "https://github.com/owner/repo/pull/10" {
		t.Fatalf("unexpected order: %v", urls)
	}

	Clear()
	if Count() != 0 {
		t.Fatalf("expected 0 after Clear, got %d", Count())
	}
}

func TestPersistenceAcrossReload(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)

	mu.Lock()
	items = nil
	loaded = false
	mu.Unlock()

	Toggle("owner/repo#5", "https://github.com/owner/repo/pull/5")

	// file should exist on disk
	if _, err := os.Stat(filepath.Join(dir, "gh-dash", "marks")); err != nil {
		t.Fatalf("marks file not written: %v", err)
	}

	// simulate a restart: drop in-memory state, keep same dir
	mu.Lock()
	items = nil
	loaded = false
	mu.Unlock()

	if !IsMarked("owner/repo#5") {
		t.Fatalf("mark did not survive reload")
	}
}

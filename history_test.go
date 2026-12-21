package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	dir := t.TempDir()
	h := history{dir: dir}
	h.add(translate, "one", "first")
	h.add(ask, "two", "second")
	h.entries[1].Favorite = true
	if err := h.save(); err != nil {
		t.Fatal(err)
	}
	restored := history{dir: dir}
	if err := restored.load(); err != nil {
		t.Fatal(err)
	}
	if len(restored.entries) != 2 || restored.entries[0].Source != "two" || !restored.entries[1].matches("FIRST", translate, true) {
		t.Fatal(restored.entries)
	}
}

func TestEvictOldAudio(t *testing.T) {
	dir := t.TempDir()
	saveClip(dir, "one", []byte(strings.Repeat("a", 8)), 10)
	time.Sleep(10 * time.Millisecond)
	saveClip(dir, "two", []byte("body"), 10)
	if len(readClip(dir, "one")) != 0 || string(readClip(dir, "two")) != "body" {
		t.Fatal("wrong eviction")
	}
}

func TestProductionLimit(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "old.mp3"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(100_000_000); err != nil {
		t.Fatal(err)
	}
	f.Close()
	ts := time.Now().Add(-time.Hour)
	if err := os.Chtimes(f.Name(), ts, ts); err != nil {
		t.Fatal(err)
	}
	saveClip(dir, "new", []byte("new audio"), 100_000_000)
	if _, err := os.Stat(f.Name()); !os.IsNotExist(err) {
		t.Fatal("cache exceeded limit")
	}
	if string(readClip(dir, "new")) != "new audio" {
		t.Fatal("new clip lost")
	}
}

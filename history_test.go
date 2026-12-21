package main

import (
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

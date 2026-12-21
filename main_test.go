package main

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestHome(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 375, 760)
	for _, s := range []string{"Translate", "Look Up", "Check", "Ask", "Speak", "History", "Settings"} {
		if !tt.HasText(s) {
			t.Fatal(s, tt.Texts())
		}
	}
	if err := tt.Click("Source text"); err != nil {
		t.Fatal(err)
	}
	tt.Type("resilient")
	if err := tt.Click("Look Up"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Open Settings") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("Clear"); err != nil || tt.HasText("resilient") {
		t.Fatal(err, tt.Texts())
	}
}
func TestAutomaticPaste(t *testing.T) {
	a := newApp()
	a.paste("hello", false)
	if a.source != "hello" {
		t.Fatal(a.source)
	}
	a.edit("draft")
	a.paste("external", false)
	if a.source != "draft" {
		t.Fatal("overwrote draft")
	}
	a.paste("external", true)
	a.edit("")
	a.paste("external", false)
	if a.source != "" {
		t.Fatal("refilled cleared text")
	}
}
func TestRestoreAndReuse(t *testing.T) {
	a := newApp()
	a.restore(entry{Action: translate, Source: "word", Result: "cached"})
	a.run(check, false)
	a.run(translate, false)
	if a.result != "cached" || a.notice != "" {
		t.Fatal("cached translation was lost")
	}
	a.edit("next")
	if a.result != "" {
		t.Fatal("stale content")
	}
}
func TestScreens(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 393, 820)
	for _, name := range []string{"Settings", "History"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Back"); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
}
func TestUseRewrite(t *testing.T) {
	a := newApp()
	a.restore(entry{Action: check, Source: "I very like this.", Result: "Use really.\nRewrite: I really like this."})
	tt := ui.NewTester(a.view, 390, 820)
	if err := tt.Click("Use"); err != nil || a.source != "I really like this." {
		t.Fatal(err, tt.Texts())
	}
}

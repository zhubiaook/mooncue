package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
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

func TestPartialResult(t *testing.T) {
	a := newApp()
	a.openAsk()
	a.action = ask
	a.result = "Incomplete"
	tt := ui.NewTester(a.view, 393, 800)
	if tt.HasText("Share") || tt.HasText("Regenerate") {
		t.Fatal("partial result has completion controls")
	}
}

func TestCopyFromSelection(t *testing.T) {
	a := newApp()
	a.paste("word", false)
	a.result = "a definition"
	a.paste("definition", false)
	if a.source != "word" {
		t.Fatal("selected answer replaced its source")
	}
}

func TestSuppressClipboardReads(t *testing.T) {
	a := newApp()
	a.ready = true
	// Reads would panic without a live platform in this headless test.
	a.cfg.AutoPaste = false
	a.activate()
	a.cfg.AutoPaste = true
	a.inactive = true
	a.activate()
	a.inactive = false
	a.page = "Settings"
	a.activate()
	a.page = ""
	a.edit("manual")
	a.activate()
	a.paste("", false)
	a.paste("   ", true)
	if a.source != "manual" {
		t.Fatal(a.source)
	}
}

func TestOfflineHistoryControls(t *testing.T) {
	a := newApp()
	a.cfg.SaveHistory = false
	a.record(ask, "private", "response")
	if len(a.past.entries) > 0 {
		t.Fatal("history disabled")
	}
	a.past.add(translate, "one", "first")
	a.past.add(check, "two", "second")
	tt := ui.NewTester(a.view, 393, 840)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	click("History")
	click("Check")
	click("Delete")
	if len(a.past.entries) != 1 || a.past.entries[0].Source != "one" {
		t.Fatal("wrong history entry deleted")
	}
	click("All")
	click("Clear History")
	click("Delete All History")
	if len(a.past.entries) != 0 {
		t.Fatal("history not cleared")
	}
}

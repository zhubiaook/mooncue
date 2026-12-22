package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCompactActions(t *testing.T) {
	a := newApp()
	a.edit("resilient")
	tt := ui.NewTester(a.view, 393, 759)
	input, _ := tt.Find("Source text")
	for i, name := range []string{lookup, translate, check, speak} {
		r, ok := tt.Find(name)
		if !ok || r.H != 68 || r.W != 88.25 || r.X != 14+92.25*float32(i) {
			t.Errorf("%s target: %+v", name, r)
		}
		if input.H >= 80 || r.Y-input.Y-input.H > 65 {
			t.Errorf("input %+v, action %+v", input, r)
		}
		if labels := tt.Texts(); slices.Contains(labels[slices.Index(labels, name)+1:], name) {
			t.Errorf("duplicate label: %s", name)
		}
		for _, dy := range []float32{2, 34, 66} {
			a.edit("resilient")
			tt.Frame()
			tt.ClickAt(r.X+r.W/2, r.Y+dy)
			if a.action != name {
				t.Errorf("tap %s at %v selected %q", name, dy, a.action)
			}
		}
	}
}

func TestCompactResults(t *testing.T) {
	for _, action := range []string{lookup, translate, check, speak, ask} {
		a := newApp()
		if action == ask {
			a.openAsk()
		}
		a.source = "resilient"
		a.action = action
		a.result = "resilient /IPA/ adjective\nA useful definition."
		tt := ui.NewTester(a.view, 393, 759)
		for _, complete := range []bool{false, true} {
			a.complete = complete
			tt.Frame()
			title := action
			want := 1
			if action == ask {
				title = "Answer"
				want = 0
			}
			count := 0
			for _, s := range tt.Texts() {
				if s == title {
					count++
				}
			}
			if count != want {
				t.Errorf("unexpected title %s: %q", title, tt.Texts())
			}
		}
		if action != lookup {
			continue
		}
		word, ok := tt.Find("resilient /IPA/ adjective")
		button, found := tt.Find("Pronounce")
		if !ok || !found || button.X < word.X+word.W || button.Y > word.Y+word.H || button.W < 44 || button.H < 44 {
			t.Fatalf("word %+v, button %+v", word, button)
		}
		if err := tt.Click("Pronounce"); err != nil || a.audioTarget.text != a.source || !tt.HasText("A useful definition.") {
			t.Fatal("failed speech must leave explanation available", err)
		}
	}
}

func TestInputLineLimits(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 393, 759)
	var prev float32
	for n := 1; n <= 8; n++ {
		a.edit(strings.Repeat("text\n", n-1) + "text")
		tt.Frame()
		r, ok := tt.Find("Source text")
		if !ok || n == 2 && r.H != prev || n > 2 && n <= 6 && r.H <= prev || n > 6 && r.H != prev {
			t.Fatalf("height at %d lines: %v after %v", n, r.H, prev)
		}
		prev = r.H
	}
}

func TestLongHeadword(t *testing.T) {
	a := newApp()
	word := "an exceptionally long phrase that takes several lines to fit in the space beside the speaker"
	a.restore(entry{Action: lookup, Source: word, Result: "\n" + word + "\nExample: A sentence."})
	tt := ui.NewTester(a.view, 320, 740)
	label, ok := tt.Find(word)
	replay, found := tt.Find("Pronounce")
	if !ok || !found || label.H <= 44 || label.X+label.W > replay.X || replay.X+replay.W > 320 {
		t.Fatalf("label %+v replay %+v", label, replay)
	}
	if err := tt.Click("Listen"); err != nil || a.audioTarget.text != "A sentence." {
		t.Fatal("wrong example", err, a.audioTarget.text)
	}
}

func TestLookupWithoutHeadword(t *testing.T) {
	for _, tc := range []struct{ result, shortcut string }{
		{"Example: Use a queue.", "Listen"},
		{"Related: buffer, backlog", "buffer"},
	} {
		a := newApp()
		a.restore(entry{Action: lookup, Source: "queue", Result: tc.result})
		tt := ui.NewTester(a.view, 393, 759)
		if !tt.HasText("queue") || !tt.HasText("Pronounce") || !tt.HasText(tc.shortcut) {
			t.Errorf("missing fallback or shortcut: %q", tt.Texts())
			continue
		}
		if err := tt.Click(tc.shortcut); err != nil {
			t.Fatal(err)
		}
		if tc.shortcut == "Listen" && a.audioTarget.text != "Use a queue." || tc.shortcut == "buffer" && a.source != "buffer" {
			t.Error("shortcut used the wrong text")
		}
	}
}

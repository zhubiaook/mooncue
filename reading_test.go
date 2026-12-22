package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCancelPronunciationWhileWaiting(t *testing.T) {
	a := newApp()
	a.source, a.action = "resilient", lookup
	cancelled := false
	a.request = func() { t.Fatal("speech cancelled the lookup") }
	a.voice = func() { cancelled = true }
	tt := ui.NewTester(a.view, 393, 759)
	if !tt.HasText("resilient") || tt.HasText("Pause") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("Pronounce"); err != nil || !cancelled || !tt.HasText("Stop") {
		t.Fatal(err, tt.Texts())
	}
	a.result = "resilient /IPA/ adjective\n1. Strong."
	tt.Frame()
	if !tt.HasText("Pronounce") || tt.HasText("Stop audio") {
		t.Fatal(tt.Texts())
	}
}

func TestReadingControlsStayInPlace(t *testing.T) {
	for _, action := range []string{lookup, ask, translate, check} {
		a := newApp()
		if action == ask {
			a.openAsk()
		}
		a.action = action
		a.source = "queue"
		a.complete = true
		a.result = map[string]string{lookup: "queue\nExample: A queue.", ask: "A queue.", translate: "A queue.", check: "Rewrite: A queue."}[action]
		tt := ui.NewTester(a.view, 393, 759)
		before, _ := tt.Find("A queue.")
		if err := tt.Click("Listen"); err != nil {
			t.Fatal(err)
		}
		after, ok := tt.Find("A queue.")
		if !ok || before != after || !tt.HasText("Open Settings") {
			t.Errorf("%s failure moved text %v to %v: %q", action, before, after, tt.Texts())
		}
		if err := tt.Click("Open Settings"); err != nil || a.page != "Settings" {
			t.Fatal(err)
		}
	}
}

func TestSenseLayout(t *testing.T) {
	a := newApp()
	long := "Build a resilient service that recovers automatically when the network fails."
	a.restore(entry{Action: lookup, Source: "resilient", Result: "resilient /IPA/ adj.\n1. Strong.\nExample: Stay strong.\nExample: " + long + "\n2) Flexible.\nTip: Bounce back.\nRelated: tough, strong"})
	tt := ui.NewTester(a.view, 393, 910)
	short, _ := tt.Find("Stay strong.")
	copyButton, _ := tt.Find("Copy")
	listen, _ := tt.Find("Listen")
	if !tt.HasText("Memory Tip") || !tt.HasText("Bounce back.") || !tt.HasText("tough") || copyButton.W < 44 || listen.X < short.X+short.W || listen.Y > short.Y+short.H || copyButton.X < listen.X+listen.W {
		t.Fatal(tt.Texts(), short, listen, copyButton)
	}
	sentence, _ := tt.Find(long)
	next, _ := tt.Find("2) Flexible.")
	if sentence.W < 300 || next.Y < sentence.Y+sentence.H+44 {
		t.Fatal("long example needs its own controls row", sentence, next)
	}
}

func TestScrolledReadingDuringPlayback(t *testing.T) {
	for _, action := range []string{lookup, translate, check, ask} {
		t.Run(action, func(t *testing.T) {
			a := newApp()
			if action == ask {
				a.openAsk()
			}
			a.source, a.action, a.complete = "term", action, true
			text := strings.Repeat("Some long readable text. ", 55)
			a.result = map[string]string{lookup: "term\n1. Meaning.\nExample: " + text, translate: text, check: "Rewrite: " + text, ask: text}[action]
			tt := ui.NewTester(a.view, 393, 680)
			initial, _ := tt.Find("Listen")
			tt.Scroll(173, 540, 0, 2000)
			before, ok := tt.Find("Listen")
			if !ok || before.Y >= initial.Y || before.Y > 630 {
				t.Fatalf("expected to scroll the speaker into view: %v to %v", initial, before)
			}
			checkFrame := func() {
				tt.Frame()
				if r, ok := tt.Find("Listen"); !ok || r != before || tt.HasText("Pause") {
					t.Fatalf("changed from %v to %v", before, r)
				}
			}
			a.audioTarget.id = 1
			if action == lookup {
				a.audioTarget.id = 2
			}
			a.voice = func() {}
			a.preparing = true
			checkFrame()
			a.preparing = false
			checkFrame()
			if err := tt.Click("Listen"); err != nil || a.voice != nil {
				t.Fatal("did not cancel", err)
			}
			checkFrame()
			if err := tt.Click("Listen"); err != nil || !tt.HasText("Open Settings") {
				t.Fatal("expected setup prompt", err)
			}
			checkFrame()
		})
	}
}

func TestUnrecognizedLookupLinesSurviveRestore(t *testing.T) {
	a := newApp()
	a.restore(entry{Action: lookup, Source: "queue", Result: "1. A line.\nExample:\nUnformatted note\nRelated: ,\nTip:"})
	tt := ui.NewTester(a.view, 393, 850)
	for _, label := range []string{"queue", "1. A line.", "Example:", "Unformatted note", "Related: ,", "Tip:"} {
		if !tt.HasText(label) {
			t.Errorf("lost %q in %q", label, tt.Texts())
		}
	}
	if a.voice != nil || tt.HasText("Listen") {
		t.Fatal("restore must remain silent and omit empty shortcuts")
	}
}

func TestInterruptedLookupKeepsPronunciation(t *testing.T) {
	a := newApp()
	a.source, a.action = "queue", lookup
	a.notice = "The response was interrupted."
	a.voice = func() {}
	tt := ui.NewTester(a.view, 393, 759)
	before, _ := tt.Find("Pronounce")
	if err := tt.Click("Pronounce"); err != nil {
		t.Fatal(err)
	}
	if after, ok := tt.Find("Pronounce"); !ok || after != before || !tt.HasText("queue") {
		t.Fatal("lost pronunciation after cancelling", tt.Texts())
	}
}

func TestLookupHeaderAfterIntroduction(t *testing.T) {
	a := newApp()
	a.restore(entry{Action: lookup, Source: "queue", Result: "Here is the explanation:\nqueue [kjuː] noun\n1. A line."})
	tt := ui.NewTester(a.view, 393, 759)
	header, ok := tt.Find("queue [kjuː] noun")
	intro, _ := tt.Find("Here is the explanation:")
	speaker, _ := tt.Find("Pronounce")
	if !ok || header.Y >= intro.Y || header.Y > speaker.Y+speaker.H || header.X+header.W > speaker.X {
		t.Fatal(header, intro, speaker)
	}
	a.complete = false
	a.result = "que"
	tt.Frame()
	if !tt.HasText("que") || !tt.HasText("queue") {
		t.Fatal("interrupted partial line lost", tt.Texts())
	}
}

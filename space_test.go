package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHomeNavigationTargets(t *testing.T) {
	for _, w := range []float32{320, 393} {
		a := newApp()
		tt := ui.NewTester(a.view, int(w), 852)
		tt.SetInsets(59, 0, 34, 0)
		if tt.HasText("MoonCue") {
			t.Error("unexpected title")
		}
		input, _ := tt.Find("Source text")
		right := float32(40)
		for _, name := range []string{"Ask", "History", "Settings"} {
			r, ok := tt.Find(name)
			if !ok || r.W < 44 || r.H < 44 || r.X < right || r.X+r.W > w || r.Y < 59 || r.Y+r.H > input.Y {
				t.Errorf("%s target %v", name, r)
			}
			right = r.X + r.W
			if err := tt.Click(name); err != nil || a.page != name {
				t.Fatal(name, err)
			}
			if err := tt.Click("Back"); err != nil || a.page != "" {
				t.Fatal("return", err)
			}
		}
	}
}

func TestScrollEndsAboveSystemInset(t *testing.T) {
	for _, page := range []string{"", ask, "History", "Settings"} {
		t.Run("page-"+page, func(t *testing.T) {
			a := newApp()
			a.page = page
			last := "Regenerate"
			maxCenterDistance := float32(38)
			switch page {
			case "History":
				a.limit = 25
				for range 8 {
					a.past.add(lookup, "queue", "A line.")
				}
				last = "Clear History"
				maxCenterDistance = 24
			case "Settings":
				a.settings()
				last = "Save History"
				maxCenterDistance = 30
			default:
				a.action = translate
				if page == ask {
					a.action = ask
				}
				a.result = strings.Repeat("A long answer. ", 160)
				a.complete = true
			}
			tt := ui.NewTester(a.view, 393, 852)
			for _, inset := range []float32{34, 320, 34} {
				tt.SetInsets(59, 0, inset, 0)
				edge := 852 - inset
				tt.Scroll(180, edge-40, 0, 5000)
				r, ok := tt.Find(last)
				if !ok || r.H <= 0 || r.Y+r.H > edge || r.Y+r.H/2 < edge-maxCenterDistance {
					t.Errorf("%s end at %v with safe edge %v", last, r, edge)
				}
			}
		})
	}
}

func TestHeaderPressFeedback(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 393, 852)
	tt.SetInsets(59, 0, 34, 0)
	tt.ClickAt(27, 85)
	if a.page != "" {
		t.Fatal("the mark should be inert")
	}
	r, _ := tt.Find("History")
	x, y := int(r.X+6), int(r.Y+22)
	idle := tt.Image().At(x, y)
	tt.FingerDown(r.X+22, r.Y+22)
	if tt.Image().At(x, y) == idle {
		t.Error("no visible feedback while pressed")
	}
	tt.FingerUp(r.X+22, r.Y+22)
	if a.page != "History" {
		t.Fatal("failed to open History")
	}
}

func TestReadingViewportFollowsContent(t *testing.T) {
	for _, action := range []string{translate, ask} {
		t.Run(action, func(t *testing.T) {
			a := newApp()
			if action == ask {
				a.openAsk()
			}
			a.action, a.complete = action, true
			tt := ui.NewTester(a.view, 320, 740)
			tt.SetInsets(44, 0, 34, 0)
			for _, dark := range []bool{false, true} {
				tt.SetDark(dark)
				a.result = "Short answer."
				tt.Frame()
				button, ok := tt.Find("Regenerate")
				if !ok || button.H == 0 {
					t.Fatal("missing final control")
				}
				// The card starts at x=14, and text starts at x=28. Sample the
				// padding between them to avoid depending on fonts or theme colors.
				frame := tt.Image()
				if frame.At(20, int(button.Y+button.H)+50) != frame.At(5, int(button.Y+button.H)+50) {
					t.Fatal("short card expanded below its controls")
				}
				a.result = strings.Repeat("A longer answer. ", 120)
				tt.Frame()
				frame = tt.Image()
				if frame.At(20, 739) == frame.At(5, 739) {
					t.Fatal("long card stopped above the bottom edge")
				}
			}
		})
	}
}

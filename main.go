package main

import (
	"log"
	"mooncue/modules/playback"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const pagePadding = 14

const (
	translate = "Translate"
	lookup    = "Look Up"
	check     = "Check"
	ask       = "Ask"
	speak     = "Speak"
)

var actions = []string{lookup, translate, check, speak}

type app struct {
	loading, inactive, saving bool
	workspace
	home        *workspace
	board       playback.Pasteboard
	versionSeen int
	ready       bool
	state
	lastPaste string
	reading   bool
	w         interface{ Update(func()) }
	page      string
}

func newApp() *app { return &app{state: state{cfg: defaults(), results: map[string]string{}}} }

func suggestion(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if strings.HasSuffix(s, "?") || strings.HasSuffix(s, "？") {
		return translate
	}
	if strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
		return translate
	}
	if len(strings.Fields(s)) <= 2 && !strings.ContainsAny(s, ".!\n") {
		return lookup
	}
	return translate
}

func chip(c *ui.Context, label string, fn func()) ui.Element {
	return ui.Button(c, label).Height(36).Padding(5, 10).Radius(12).FontSize(14).OnClick(fn)
}

// Reaching the safe bottom lets MyGo extend scrolling under the home
// indicator. Keep the trailing gap inside the scrollable content.
func pageScroll(c *ui.Context, key string, gap float32, content func()) {
	ui.Scroll(c.Key(key)).FillWidth().Grow(1).Children(func() {
		ui.Column(c).FillWidth().Gap(gap).PaddingBottom(6).Children(content)
	})
}

func (a *app) view(c *ui.Context) {
	t := *c.Theme()
	bg, card, blue, tint := ui.Hex("#F2F5FA"), ui.Hex("#FFFFFF"), ui.Hex("#175FD4"), ui.Hex("#DFECFF")
	if t.Dark {
		bg, card, blue, tint = ui.Hex("#10131A"), ui.Hex("#1D2330"), ui.Hex("#88BAFF"), ui.Hex("#213A61")
	}
	t.Background = bg
	c.SetTheme(&t)
	top, gap := float32(pagePadding), float32(pagePadding)
	if a.page == "" {
		top = 4
		gap -= actionInset
	}
	ui.Column(c.Key("page-"+a.page)).Fill().Padding(top, pagePadding, 0, pagePadding).Gap(gap).Children(func() {
		if a.loading {
			ui.Text(c, "Opening MoonCue…").TextColor(t.TextMuted)
			return
		}
		if a.page == ask {
			a.askView(c, card, blue)
			a.audioToast(c)
			return
		}
		if a.page != "" {
			a.secondary(c, card)
			return
		}
		a.header(c, blue, tint)
		ui.Column(c).FillWidth().Background(card).Radius(20).Padding(12).Gap(6).Children(func() {
			ui.TextArea(c, &a.source).Label("Source text").Placeholder("Type or paste text…").FillWidth().MinHeight(0).Lines(2, 6).FontSize(18).Border(0, card).Background(card).OnChange(func() { a.edit(a.source) })
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				chip(c, "Paste", func() { a.paste(mygo.Clipboard.ReadText(), true) }).TextColor(blue)
				ui.Spacer(c)
				chip(c, "Clear", func() { a.edit("") })
			})
		})
		a.actionRow(c, card, blue, tint)
		pageScroll(c, a.action+"-output", 12, func() { a.output(c, card) })
		a.audioToast(c)
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		a.loading = true
		a.w = mygo.NewWindow(mygo.WindowOptions{Title: "MoonCue", Width: 410, Height: 820, Content: ui.View(a.view)})
		mygo.App.OnDidBecomeActive(func() { a.inactive = false; a.w.Update(a.activate) })
		mygo.App.OnDidResignActive(func() { a.inactive = true })
		if runtime.GOOS == "ios" {
			a.board, _ = playback.NewPasteboard()
		}
		// Let the window draw before iOS can present a paste permission alert.
		go func() {
			initial := newApp()
			initial.load()
			a.w.Update(func() {
				a.cfg = initial.cfg
				a.past = initial.past
				a.cacheDir = initial.cacheDir
				a.notice = initial.notice
				a.loading = false
				a.activate()
			})
		}()
		time.AfterFunc(350*time.Millisecond, func() { a.w.Update(func() { a.ready = true; a.activate() }) })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *app) edit(s string) {
	a.stop()
	a.complete = false
	a.result = ""
	if a.home == nil {
		clear(a.results)
	}
	a.source = s
	a.dirty = s != ""
	a.notice = ""
	a.action = ""
}

func (a *app) paste(s string, manual bool) {
	if strings.TrimSpace(s) == "" {
		return
	}
	same := a.lastPaste == s
	a.lastPaste = s
	if !manual && (same || a.dirty || strings.Contains(a.result, s)) {
		return
	}
	a.edit(s)
	a.dirty = false
}

func (a *app) activate() {
	if !a.ready || a.loading || a.inactive || !a.cfg.AutoPaste || a.reading || a.page != "" {
		return
	}
	a.reading = true
	defer func() { a.reading = false }()
	if a.board != nil {
		token := a.board.Version()
		if token == a.versionSeen {
			return
		}
		a.versionSeen = token
	}
	if !a.dirty {
		a.paste(mygo.Clipboard.ReadText(), false)
	}
}

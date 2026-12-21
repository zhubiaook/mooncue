package main

import (
	"log"
	"moondemo/modules/playback"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	translate = "Translate"
	lookup    = "Look Up"
	check     = "Check"
	ask       = "Ask"
	speak     = "Speak"
)

var actions = []string{lookup, translate, check, speak}
var symbols = map[string]string{translate: "⇄", lookup: "Aa", check: "✓", speak: "▷"}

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

func (a *app) view(c *ui.Context) {
	t := c.Theme()
	bg, card, blue, tint := ui.Hex("#F2F5FA"), ui.Hex("#FFFFFF"), ui.Hex("#175FD4"), ui.Hex("#DFECFF")
	if t.Dark {
		bg, card, blue, tint = ui.Hex("#10131A"), ui.Hex("#1D2330"), ui.Hex("#88BAFF"), ui.Hex("#213A61")
	}
	ui.Column(c.Key("page-" + a.page)).Fill().Background(bg).Padding(14).Gap(14).Children(func() {
		if a.loading {
			ui.Text(c, "Opening Moon…").TextColor(t.TextMuted)
			return
		}
		if a.page == ask {
			a.askView(c, card, blue)
			return
		}
		if a.page != "" {
			a.secondary(c, card)
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, "Moon").FontSize(30).Bold().Grow(1)
			chip(c, "Ask", a.openAsk).TextColor(blue).Bold()
			chip(c, "History", func() { a.page = "History"; a.confirm = false; a.limit = 25 })
			chip(c, "Settings", a.settings)
		})
		ui.Column(c).FillWidth().Background(card).Radius(20).Padding(12).Gap(6).Children(func() {
			ui.TextArea(c, &a.source).Label("Source text").Placeholder("Type or paste text…").FillWidth().Lines(3, 6).FontSize(18).Border(0, card).Background(card).OnChange(func() { a.edit(a.source) })
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				chip(c, "Paste", func() { a.paste(mygo.Clipboard.ReadText(), true) }).TextColor(blue)
				ui.Spacer(c)
				chip(c, "Clear", func() { a.edit("") })
			})
		})
		hint := suggestion(a.source)
		ui.Row(c).FillWidth().Gap(4).Children(func() {
			for _, name := range actions {
				color, face := t.Text, card
				if name == hint && a.action == "" || name == a.action {
					color, face = blue, tint
				}
				ui.ButtonBase(c).Label(name).Disabled(hint == "").Width(0).Grow(1).Height(68).Radius(14).Background(face).OnClick(func() { a.run(name, false) }).Children(func() {
					ui.Column(c).Fill().Center().Gap(4).Children(func() {
						ui.Text(c, symbols[name]).FontSize(22).Bold().TextColor(blue)
						ui.Text(c, name).FontSize(12).Bold().TextColor(color)
					})
				})
			}
		})
		ui.Scroll(c.Key(a.action + "-output")).FillWidth().Grow(1).Children(func() {
			ui.Column(c).FillWidth().Gap(12).Children(func() {
				a.output(c, card)
			})
		})
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		a.loading = true
		a.w = mygo.NewWindow(mygo.WindowOptions{Title: "Moon", Width: 410, Height: 820, Content: ui.View(a.view)})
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

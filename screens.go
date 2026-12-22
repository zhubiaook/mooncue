package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *app) settings() {
	a.page = "Settings"
	a.draft = a.cfg
	a.preview = nil
	a.formMessage = ""
}

func (a *app) saveSettings() {
	a.draft = a.draft.normalized()
	if err := a.draft.validate(a.cfg); err != nil {
		a.formMessage = err.Error()
		return
	}
	s := a.draft
	a.stop()
	a.saving = true
	go func() {
		b, _ := json.Marshal(s)
		err := mygo.Secrets.Set(storeKey, b)
		a.w.Update(func() {
			a.saving = false
			if err != nil {
				a.formMessage = "Unable to save to Keychain."
				return
			}
			if s.Base != a.cfg.Base || s.Model != a.cfg.Model || s.Token != a.cfg.Token {
				clear(a.results)
			}
			a.cfg = s
			a.notice = ""
			a.returnToWorkspace()
		})
	}()
}

func readSettingsFile(path string, old settings) (settings, error) {
	f, e := os.Open(path)
	if e != nil {
		return old, errors.New("Unable to open settings file.")
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if e != nil || len(data) > 1<<20 {
		return old, errors.New("Unable to read settings. Choose a file under 1 MB.")
	}
	return importSettings(data, old)
}

func (a *app) importFile() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "Import MoonCLI settings"})
	if err != nil {
		a.formMessage = "Unable to open file."
		return
	}
	if len(paths) == 0 {
		return
	}
	a.stop()
	old := a.cfg
	a.saving = true
	go func() {
		s, e := readSettingsFile(paths[0], old)
		a.w.Update(func() {
			a.saving = false
			if e != nil {
				a.formMessage = e.Error()
				return
			}
			a.preview = &s
			a.formMessage = ""
		})
	}()
}

func (a *app) testService(voice bool) {
	s := a.draft.normalized()
	if err := s.validateService(a.cfg, voice); err != nil {
		a.formMessage = err.Error()
		return
	}
	if voice && !s.voiceReady() || !voice && !s.modelReady() {
		a.formMessage = "Complete the service details first."
		return
	}
	a.stop()
	ctx, cancel := context.WithCancel(context.Background())
	a.request = cancel
	a.formMessage = "Testing…"
	go func() {
		var err error
		if voice {
			err = play(ctx, s, "Welcome to Moon.", "", playOptions{1, 0, 1}, nil, func(int) {}, true)
		} else {
			err = stream(ctx, client, s, ask, "Reply with OK.", func(string) {})
		}
		a.w.Update(func() {
			if ctx.Err() != nil {
				return
			}
			cancel()
			a.request = nil
			if s != a.draft.normalized() {
				a.formMessage = ""
				return
			}
			if err != nil {
				a.formMessage = err.Error()
			} else {
				a.formMessage = "Connection successful."
			}
		})
	}()
}

func field(c *ui.Context, name string, v *string, secret bool) {
	ui.Text(c, name).FontSize(13).TextColor(c.Theme().TextMuted)
	e := ui.TextInput(c, v).Label(name).FillWidth().Height(40).Radius(10).FontSize(16)
	if secret {
		e.Password()
	}
}

const cardPadding = 14

func section(c *ui.Context, name string, card ui.Color, fn func()) {
	ui.Column(c).FillWidth().Radius(16).Background(card).Padding(cardPadding).Gap(9).Children(func() {
		if name != "" {
			ui.Text(c, name).FontSize(18).Bold()
		}
		fn()
	})
}

func toggle(c *ui.Context, name string, v *bool) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() { ui.Text(c, name).Grow(1); ui.Switch(c, v).Label(name) })
}

func (a *app) secondary(c *ui.Context, card ui.Color) {
	if a.saving {
		ui.Text(c, "Updating settings…")
		return
	}
	config := a.page == "Settings"
	before := a.draft
	defer func() {
		if config && a.draft != before {
			a.formMessage = ""
			if a.request != nil {
				a.stop()
			}
		}
	}()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
		chip(c, "Back", func() {
			if config {
				a.stop()
			}
			a.returnToWorkspace()
		})
		ui.Text(c, a.page).Bold().FontSize(22).Grow(1)
		if config && a.preview == nil {
			ui.PrimaryButton(c, "Save").Height(38).OnClick(a.saveSettings)
		}
	})
	if config && a.formMessage != "" {
		ui.Text(c, a.formMessage).FillWidth()
	}
	ui.Scroll(c.Key(a.page)).FillWidth().Grow(1).Children(func() {
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			if !config {
				a.historyView(c, card)
				return
			}
			if p := a.preview; p != nil {
				section(c, "Review import", card, func() {
					ui.Text(c, "Confirm these service destinations before saving.")
					if p.modelReady() {
						ui.Text(c, "Model · "+host(p.Base)+"  ••••••")
					}
					if p.voiceReady() {
						ui.Text(c, "Speech · "+host(p.Endpoint)+"  ••••••")
					}
					chip(c, "Apply Import", func() { a.draft = *p; a.preview = nil; a.saveSettings() })
					chip(c, "Cancel", func() { a.preview = nil })
				})
				return
			}
			d := &a.draft
			chip(c, "Import from MoonCLI", a.importFile).FillWidth().Height(44)
			section(c, "Language Model", card, func() {
				field(c, "API Base URL", &d.Base, false)
				field(c, "API Key", &d.Token, true)
				field(c, "Model", &d.Model, false)
				chip(c, "Test Connection", func() { a.testService(false) })
			})
			section(c, "Speech", card, func() {
				field(c, "Speech API Key", &d.VoiceKey, true)
				field(c, "Resource ID", &d.Resource, false)
				field(c, "Voice", &d.Voice, false)
				field(c, "Endpoint", &d.Endpoint, false)
				chip(c, "Test Voice", func() { a.testService(true) })
			})
			section(c, "Playback", card, func() {
				field(c, "Speak plays · 1–100", &d.Count, false)
				field(c, "Interval in seconds", &d.Gap, false)
				field(c, "Look Up plays · 1–100", &d.PronounceCount, false)
				field(c, "Volume · 0–10", &d.Gain, false)
			})
			section(c, "Preferences", card, func() {
				toggle(c, "Auto Paste", &d.AutoPaste)
				toggle(c, "Auto Pronunciation", &d.Pronounce)
				toggle(c, "Save History", &d.SaveHistory)
			})
		})
	})
}

func (a *app) historyView(c *ui.Context, card ui.Color) {
	ui.TextInput(c, &a.search).Label("Search").Placeholder("Search history").Height(42).FillWidth()
	ui.Row(c).Wrap().Gap(5).Children(func() {
		for _, v := range append([]string{""}, actions...) {
			label := v
			if label == "" {
				label = "All"
			}
			b := chip(c, label, func() { a.filter = v })
			if a.filter == v {
				b.TextColor(c.Theme().Accent).Bold()
			}
		}
	})
	toggle(c, "Favorites only", &a.favorites)
	n := 0
	for i, e := range a.past.entries {
		if !e.matches(a.search, a.filter, a.favorites) {
			continue
		}
		if n >= a.limit {
			chip(c, "Show more", func() { a.limit += 25 })
			break
		}
		n++
		section(c.Key(e.ID), e.Action, card, func() {
			ui.Text(c, e.Source).Bold().MaxLines(2).FillWidth()
			ui.Text(c, strings.TrimSpace(e.Result)).MaxLines(3).FillWidth()
			ui.Row(c).Gap(5).Children(func() {
				chip(c, "Open", func() { a.restore(e) })
				label := "Favorite"
				if e.Favorite {
					label = "Unstar"
				}
				chip(c, label, func() { a.past.entries[i].Favorite = !e.Favorite; a.persist() })
				chip(c, "Delete", func() { a.past.entries = append(a.past.entries[:i], a.past.entries[i+1:]...); a.persist() })
			})
		})
	}
	if n == 0 {
		ui.Text(c, "No matching history.").TextColor(c.Theme().TextMuted)
	}
	if len(a.past.entries) > 0 {
		if a.confirm {
			chip(c, "Delete All History", func() { a.confirm = false; a.past.entries = nil; a.persist() })
			chip(c, "Cancel", func() { a.confirm = false })
		} else {
			chip(c, "Clear History", func() { a.confirm = true })
		}
	}
}

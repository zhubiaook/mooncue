package main

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *app) output(c *ui.Context, card ui.Color) {
	if a.request != nil {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Working…").Grow(1)
			chip(c, "Stop", a.stop)
		})
	}
	if a.voice != nil {
		ui.Text(c, a.progress).Bold()
		ui.Row(c).Gap(5).Children(func() {
			label := "Pause"
			if a.paused {
				label = "Resume"
			}
			chip(c, label, func() {
				select {
				case a.pause <- !a.paused:
					a.paused = !a.paused
				default:
				}
			})
			chip(c, "Restart", func() { a.say(a.spoken, a.action == speak) })
			chip(c, "Stop audio", a.stopVoice)
		})
	}
	if a.notice != "" || a.speechError != "" {
		if a.notice != "" {
			ui.Text(c, a.notice).FillWidth()
		}
		if a.speechError != "" {
			ui.Text(c, a.speechError).FillWidth()
		}
		ui.Row(c).Gap(6).Children(func() {
			if a.notice != "" && a.cfg.modelReady() && a.action != "" {
				chip(c, "Retry", func() { a.run(a.action, true) })
			}
			if a.speechError != "" && a.cfg.voiceReady() {
				chip(c, "Retry audio", func() { a.say(a.spoken, a.action == speak) })
			}
			chip(c, "Open Settings", a.settings)
		})
	}
	if a.action == speak {
		ui.Textf(c, "%s plays  ·  %ss interval  ·  %s× volume", a.cfg.Count, a.cfg.Gap, a.cfg.Gain).TextColor(c.Theme().TextMuted)
		chip(c, "Playback Settings", a.settings)
	}
	if a.result == "" {
		return
	}
	section(c, "", card, func() {
		if !a.complete || a.action == speak {
			ui.Text(c, a.result).FontSize(17).FillWidth().Selectable()
			return
		}
		if a.action == ask {
			a.snippet(c, a.result, true, false)
		} else {
			body := strings.TrimSpace(a.result)
			if a.action == lookup {
				first, rest, _ := strings.Cut(body, "\n")
				if strings.HasPrefix(first, "Example:") || strings.HasPrefix(first, "Related:") {
					a.headword(c, a.source)
				} else {
					a.headword(c, strings.TrimSpace(first))
					body = rest
				}
			}
			for i, line := range strings.Split(body, "\n") {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				ctx := c.Key(i)
				switch {
				case a.action == translate:
					a.snippet(ctx, line, true, false)
				case a.action == check && strings.HasPrefix(line, "Rewrite:"):
					a.snippet(ctx, strings.TrimSpace(strings.TrimPrefix(line, "Rewrite:")), false, true)
				case a.action == lookup && strings.HasPrefix(line, "Example:"):
					a.snippet(ctx, strings.TrimSpace(strings.TrimPrefix(line, "Example:")), false, false)
				case a.action == lookup && strings.HasPrefix(line, "Related:"):
					ui.Row(ctx).Wrap().Gap(5).Children(func() {
						for _, part := range strings.Split(strings.TrimPrefix(line, "Related:"), ",") {
							word := strings.TrimSpace(part)
							if word != "" {
								chip(ctx, word, func() { a.edit(word); a.run(lookup, false) })
							}
						}
					})
				default:
					ui.Text(ctx, line).FillWidth().FontSize(17).Selectable()
				}
			}
		}
		chip(c, "Regenerate", func() { a.run(a.action, true) })
	})
}

func (a *app) snippet(c *ui.Context, text string, share, use bool) {
	ui.Text(c, text).Selectable().FillWidth().FontSize(18)
	ui.Row(c).Gap(5).Children(func() {
		chip(c, "Copy", func() {
			mygo.Clipboard.WriteText(text)
			if a.action != ask {
				a.lastPaste = text
			}
			if a.board != nil {
				a.versionSeen = a.board.Version()
			}
		})
		chip(c, "Listen", func() { a.say(text, false) })
		if share {
			chip(c, "Share", func() {
				if mygo.Share(mygo.ShareOptions{Text: text}) != nil {
					a.notice = "Could not share."
				}
			})
		}
		if use {
			chip(c, "Use", func() { a.edit(text) })
		}
	})
}

func (a *app) headword(c *ui.Context, word string) {
	ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, word).Width(0).Grow(1).FontSize(18).Bold().Selectable()
		ui.ButtonBase(c.Key("pronounce")).Label("Pronounce").Size(44, 44).OnClick(func() { a.say(a.source, false) }).Children(func() {
			ui.Icon(c, actionIcons[speak]).Size(24, 24).TextColor(c.Theme().Accent)
		})
	})
}

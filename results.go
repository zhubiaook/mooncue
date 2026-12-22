package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func (a *app) output(c *ui.Context, card ui.Color) {
	if a.request != nil {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Working…").Grow(1)
			chip(c, "Stop", a.stop)
		})
	}
	if a.action == speak && a.voice != nil {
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
			chip(c, "Restart", func() { a.say(a.audioTarget) })
			chip(c, "Stop audio", a.stopVoice)
		})
	}
	showAudioError := a.action == speak && a.speechError != ""
	if a.notice != "" || showAudioError {
		if a.notice != "" {
			ui.Text(c, a.notice).FillWidth()
		}
		if showAudioError {
			ui.Text(c, a.speechError).FillWidth()
		}
		ui.Row(c).Gap(6).Children(func() {
			if a.notice != "" && a.cfg.modelReady() && a.action != "" {
				chip(c, "Retry", func() { a.run(a.action, true) })
			}
			if showAudioError && a.cfg.voiceReady() {
				chip(c, "Retry audio", func() { a.say(a.audioTarget) })
			}
			chip(c, "Open Settings", a.settings)
		})
	}
	if a.action == speak {
		ui.Textf(c, "%s plays  ·  %ss interval  ·  %s× volume", a.cfg.Count, a.cfg.Gap, a.cfg.Gain).TextColor(c.Theme().TextMuted)
		chip(c, "Playback Settings", a.settings)
	}
	if a.result == "" && a.action != lookup {
		return
	}
	section(c, "", card, func() {
		switch {
		case a.action == lookup:
			a.vocabulary(c)
			if !a.complete {
				return
			}
		case !a.complete || a.action == speak:
			ui.Text(c, a.result).FontSize(17).FillWidth().Selectable()
			return
		case a.action == ask:
			a.snippet(c, resultTarget{1, a.result})
		default:
			for i, raw := range strings.Split(a.result, "\n") {
				line := strings.TrimSpace(raw)
				if line == "" {
					continue
				}
				rewrite, ok := strings.CutPrefix(line, "Rewrite:")
				switch {
				case a.action == translate:
					a.snippet(c, resultTarget{i + 1, line})
				case a.action == check && ok:
					a.snippet(c, resultTarget{i + 1, strings.TrimSpace(rewrite)})
				default:
					ui.Text(c.Key(i+1), line).FillWidth().FontSize(17).Selectable()
				}
			}
		}
		chip(c, "Regenerate", func() { a.run(a.action, true) })
	})
}

const resultTargetSize = 44

var copyIcon = outline("M8 8 H20 V21 H8 Z M15 5 V3 H3 V16 H5")
var shareIcon = outline("M12 15 V3 M7 8 L12 3 L17 8 M6 11 H4 V21 H20 V11 H18")

func resultButton(c *ui.Context, label string, icon *ui.SVG, fn func()) {
	ui.ButtonBase(c.Key(label)).Label(label).Size(resultTargetSize, resultTargetSize).OnClick(fn).Children(func() {
		ui.Icon(c, icon).Size(22, 22).TextColor(c.Theme().TextMuted)
	})
}

func (a *app) copyButton(c *ui.Context, target resultTarget) {
	id, text := target.id, target.text
	icon := copyIcon
	if d := time.Until(a.copiedUntil); a.copied == id && d > 0 {
		icon = actionIcons[check]
		c.After(d)
	}
	resultButton(c, "Copy", icon, func() {
		if err := mygo.Clipboard.Write(transfer.TextData(text)); err != nil {
			a.copied = 0
			c.Toast("Could not copy text.")
			return
		}
		a.copied, a.copiedUntil = id, time.Now().Add(time.Second)
		if a.action != ask {
			a.lastPaste = text
		}
		if a.board != nil {
			a.versionSeen = a.board.Version()
		}
	})
}

func (a *app) snippet(c *ui.Context, target resultTarget) {
	id, text := target.id, target.text
	ui.Text(c.Key(id), text).Selectable().FillWidth().FontSize(18)
	ui.Row(c.Key(-id)).AlignItems(ui.Center).Children(func() {
		a.listen(c, "Listen", target)
		a.copyButton(c, target)
		if a.action == check {
			chip(c, "Use", func() { a.edit(text) })
			return
		}
		resultButton(c, "Share", shareIcon, func() {
			if mygo.Share(mygo.ShareOptions{Text: text}) != nil {
				a.notice = "Could not share."
			}
		})
	})
}

func (a *app) listen(c *ui.Context, label string, target resultTarget) {
	active := a.voice != nil && a.audioTarget.id == target.id
	ui.ButtonBase(c.Key(label)).Label(label).AccessSelected(active).Size(resultTargetSize, resultTargetSize).OnClick(func() {
		if active {
			a.stopVoice()
			return
		}
		a.say(target)
	}).Children(func() {
		if active && a.preparing {
			ui.Spinner(c).Size(20, 20)
			return
		}
		ink := c.Theme().TextMuted
		if active {
			ink = c.Theme().Accent
		}
		ui.Icon(c, actionIcons[speak]).Size(24, 24).TextColor(ink)
	})
}

func (a *app) audioToast(c *ui.Context) {
	if a.action == speak || a.speechError == "" {
		return
	}
	remaining := time.Until(a.speechErrorUntil)
	if remaining <= 0 {
		return
	}
	c.After(remaining)
	ui.Row(c.Key("audio-error")).Absolute().Left(pagePadding).Right(pagePadding).Top(10).AlignItems(ui.Center).Gap(6).Padding(10).Radius(16).Background(ui.Hex("#263449")).Children(func() {
		ui.Text(c, a.speechError).Width(0).Grow(1).FontSize(15).TextColor(ui.Hex("#FFFFFF"))
		if a.cfg.voiceReady() {
			chip(c, "Retry audio", func() { a.say(a.audioTarget) })
		} else {
			chip(c, "Open Settings", func() { a.stopVoice(); a.settings() })
		}
	})
}

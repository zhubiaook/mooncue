package main

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// A workspace owns only the input and output currently on screen. Home's
// result cache belongs to Home and is never used to store a temporary answer.
type workspace struct {
	source, notice, action, result string
	dirty, complete                bool
}

func (a *app) openAsk() {
	a.stop()
	saved := a.workspace
	a.home = &saved
	a.workspace = workspace{}
	a.page = ask
}

func (a *app) closeAsk() {
	a.stop()
	a.workspace = *a.home
	a.home = nil
	a.page = ""
}

func (a *app) returnToWorkspace() {
	a.page = ""
	if a.home != nil {
		a.page = ask
	}
}

func (a *app) askView(c *ui.Context, card, blue ui.Color) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		chip(c, "Back", a.closeAsk)
		ui.Text(c, "Ask").Bold().FontSize(22).Grow(1).TextAlign(ui.Center)
		chip(c, "Clear", func() { a.edit("") })
	})
	ui.Column(c).FillWidth().Background(card).Radius(20).Padding(12).Gap(8).Children(func() {
		ui.TextArea(c.Key("question"), &a.source).Label("Question").Placeholder("Ask anything…").AutoFocus().FillWidth().Lines(3, 5).FontSize(18).Border(0, card).Background(card).OnChange(func() { a.edit(a.source) })
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			chip(c, "Paste", func() {
				if s := mygo.Clipboard.ReadText(); strings.TrimSpace(s) != "" {
					a.edit(s)
				}
			}).TextColor(blue)
			ui.Spacer(c)
			ui.PrimaryButton(c, "Send").Height(40).Width(88).Radius(14).Disabled(strings.TrimSpace(a.source) == "" || a.request != nil).OnClick(func() { a.run(ask, false) })
		})
	})
	ui.Scroll(c.Key("answer")).FillWidth().Grow(1).Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			if a.action == "" {
				ui.Text(c, "Questions and answers aren’t saved in History.").FontSize(14).TextColor(c.Theme().TextMuted)
			}
			a.output(c, card)
		})
	})
}

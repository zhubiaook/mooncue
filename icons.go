package main

import "github.com/egoist/mygo/ui"

const (
	actionTargetHeight = 68
	actionFaceHeight   = 48
	actionInset        = (actionTargetHeight - actionFaceHeight) / 2
)

func outline(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.85" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

var actionIcons = map[string]*ui.SVG{
	lookup:    outline("M12 6 C9 4 5 4 2 5 V19 C5 18 9 18 12 20 C15 18 19 18 22 19 V5 C19 4 15 4 12 6 V20"),
	translate: outline("M3 8 H21 L17 4 M21 16 H3 L7 20"),
	check:     outline("M22 12 A10 10 0 1 1 2 12 A10 10 0 1 1 22 12 Z M7.5 12 L10.5 15 L16.5 9"),
	speak:     outline("M3 9 H7 L12 5 V19 L7 15 H3 Z M15.5 9 Q18 12 15.5 15 M18.5 5.5 Q24.5 12 18.5 18.5"),
}

func (a *app) actionRow(c *ui.Context, card, blue, tint ui.Color) {
	hint := suggestion(a.source)
	idle, disabled, active := ui.Hex("#414B5B"), ui.Hex("#A3ACBC"), ui.Hex("#175FD4")
	if c.Theme().Dark {
		idle, disabled, active = ui.Hex("#D0D6E1"), ui.Hex("#687487"), ui.Hex("#2064CD")
	}
	ui.Row(c).FillWidth().Gap(4).Children(func() {
		for _, name := range actions {
			selected := a.action == name
			ink, face := idle, card
			switch {
			case hint == "":
				ink = disabled
			case selected:
				ink, face = ui.RGB(255, 255, 255), active
			case name == hint && a.action == "":
				ink, face = blue, tint
			}
			// The transparent insets above and below the face remain tappable.
			ui.ButtonBase(c.Key(name)).Label(name).AccessSelected(selected).Disabled(hint == "").DimDisabled(false).
				Width(0).Grow(1).Height(actionTargetHeight).OnClick(func() { a.run(name, false) }).Children(func() {
				ui.Row(c).FillWidth().Height(actionFaceHeight).Center().Background(face).Radius(14).Children(func() {
					ui.Icon(c, actionIcons[name]).Size(24, 24).TextColor(ink)
				})
			})
		}
	})
}

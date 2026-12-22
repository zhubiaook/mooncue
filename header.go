package main

import (
	_ "embed"

	"github.com/egoist/mygo/ui"
)

//go:embed resources/mooncue.svg
var moonCueSVG string

var (
	moonCueMark  = ui.MustParseSVG([]byte(moonCueSVG))
	askIcon      = outline("M20.8 12 A8.8 8.8 0 1 0 4.4 16.5 L3 21 L7.9 19.8 A8.8 8.8 0 0 0 20.8 12 Z M9.6 9.4 C9.8 6.4 14.6 6.4 14.6 9.4 C14.6 11.6 12 11.3 12 13.4 M12 16.4 V16.6")
	historyIcon  = outline("M3 4 V9 H8 M3.3 9 A9 9 0 1 1 3.4 15 M12 7 V12 L15.4 14.1")
	settingsIcon = outline("M10 2 H14 L14.7 4.6 L17 5.9 L19.6 5.3 L21.6 8.7 L19.7 10.7 V13.3 L21.6 15.3 L19.6 18.7 L17 18.1 L14.7 19.4 L14 22 H10 L9.3 19.4 L7 18.1 L4.4 18.7 L2.4 15.3 L4.3 13.3 V10.7 L2.4 8.7 L4.4 5.3 L7 5.9 L9.3 4.6 Z M15.4 12 A3.4 3.4 0 1 1 8.6 12 A3.4 3.4 0 1 1 15.4 12 Z")
)

func (a *app) header(c *ui.Context, blue, tint ui.Color) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
		ui.Icon(c, moonCueMark).Size(26, 26).TextColor(blue)
		ui.Spacer(c)
		button := func(label string, icon *ui.SVG, click func()) {
			b := ui.ButtonBase(c.Key(label)).Label(label).Size(44, 44).Radius(12).OnClick(click)
			ink := c.Theme().Text
			if b.Pressed() {
				b.Background(tint)
				ink = blue
			}
			b.Children(func() { ui.Icon(c, icon).Size(23, 23).TextColor(ink) })
		}
		button(ask, askIcon, a.openAsk)
		button("History", historyIcon, func() { a.page = "History"; a.confirm = false; a.limit = 25 })
		button("Settings", settingsIcon, a.settings)
	})
}

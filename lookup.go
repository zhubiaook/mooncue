package main

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
)

var numberedSense = regexp.MustCompile(`^[0-9]+[.)]\s+\S`)

func (a *app) vocabulary(c *ui.Context) {
	body := strings.TrimSpace(a.result)
	first, rest, _ := strings.Cut(body, "\n")
	first = strings.TrimSpace(first)
	word := a.source
	switch {
	case numberedSense.MatchString(first), strings.HasPrefix(first, "Example:"), strings.HasPrefix(first, "Related:"), strings.HasPrefix(first, "Tip:"):
	case !a.complete && strings.HasPrefix(a.source, first):
		body = rest
	case first != "":
		word, body = first, rest
	}
	a.headword(c, word)
	if !a.complete {
		if body != "" {
			ui.Text(c, body).FillWidth().FontSize(17).Selectable()
		}
		return
	}
	seenSense := false
	for i, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		id := i + 1
		example, isExample := strings.CutPrefix(line, "Example:")
		tip, isTip := strings.CutPrefix(line, "Tip:")
		related, isRelated := strings.CutPrefix(line, "Related:")
		switch {
		case numberedSense.MatchString(line):
			if seenSense {
				ui.Divider(c).FillWidth()
			}
			seenSense = true
			ui.Text(c.Key(id), line).FillWidth().FontSize(17).Bold().Selectable()
		case isExample && strings.TrimSpace(example) != "":
			a.example(c, id, strings.TrimSpace(example))
		case isTip && strings.TrimSpace(tip) != "":
			ui.Divider(c).FillWidth()
			ui.Text(c, "Memory Tip").Bold().FontSize(16)
			ui.Text(c.Key(id), strings.TrimSpace(tip)).FillWidth().FontSize(16).Selectable()
		case isRelated && strings.Trim(related, ", \t") != "":
			ui.Text(c, "Related").Bold().FontSize(16)
			ui.Row(c.Key(id)).Wrap().Gap(5).Children(func() {
				for j, part := range strings.Split(related, ",") {
					if word := strings.TrimSpace(part); word != "" {
						chip(c.Key(j), word, func() { a.edit(word); a.run(lookup, false) })
					}
				}
			})
		default:
			ui.Text(c.Key(id), line).FillWidth().FontSize(17).Selectable()
		}
	}
}

func (a *app) headword(c *ui.Context, word string) {
	ui.Row(c.Key("headword")).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
		name, ipa, found := strings.Cut(word, " /")
		if found && strings.Contains(ipa, "/") {
			ui.RichText(c, ui.Span{Text: name, Size: 21, Weight: 700}, ui.Span{Text: " /" + ipa, Size: 16, Color: c.Theme().TextMuted}).Width(0).Grow(1).Selectable()
		} else {
			ui.Text(c, word).Width(0).Grow(1).FontSize(21).Bold().Selectable()
		}
		a.listen(c, 0, "Pronounce", a.source)
	})
}

func (a *app) example(c *ui.Context, id int, text string) {
	const inset = 10
	width, _ := c.Size()
	tw, _ := c.MeasureText(0, ui.Span{Text: text, Size: 16})
	// Account for the page and card padding, indent, gap and two targets.
	inline := tw+4*14+inset+6+2*44 <= width
	ui.Column(c.Key(id)).FillWidth().PaddingLeft(inset).Children(func() {
		label := func() ui.Element { return ui.Text(c, text).FontSize(16).TextColor(c.Theme().TextMuted).Selectable() }
		if !inline {
			label().FillWidth()
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			if inline {
				label().Width(0).Grow(1).MarginRight(6)
			} else {
				ui.Spacer(c)
			}
			a.listen(c, id, "Listen", text)
			a.copyButton(c, id, text)
		})
	})
}

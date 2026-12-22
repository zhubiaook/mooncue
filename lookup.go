package main

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
)

var headerDetail = regexp.MustCompile(`(?i)^(?:[/\[(]|(?:noun|verb|adjective|adverb|pronoun|preposition|conjunction|interjection|phrase|adj|adv|n|v)\b)`)

var numberedSense = regexp.MustCompile(`^[0-9]+[.)]\s+\S`)

// Extract only a matching header. Keep introductions and unfamiliar lines
// in their original order, even if the provider omitted the header.
func (a *app) lookupHeader() (string, string) {
	source := strings.TrimSpace(a.source)
	body := strings.TrimSpace(a.result)
	lines := strings.Split(body, "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if len(line) < len(source) || !strings.EqualFold(line[:len(source)], source) {
			continue
		}
		detail := strings.TrimSpace(line[len(source):])
		if detail == "" || headerDetail.MatchString(detail) {
			return line, strings.Join(append(lines[:i], lines[i+1:]...), "\n")
		}
	}
	if a.request != nil && strings.HasPrefix(source, body) {
		body = ""
	}
	return source, body
}

func (a *app) vocabulary(c *ui.Context) {
	word, body := a.lookupHeader()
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
			a.example(c, resultTarget{id, strings.TrimSpace(example)})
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
		name := strings.TrimSpace(a.source)
		if len(word) > len(name) {
			ui.RichText(c,
				ui.Span{Text: word[:len(name)], Size: 21, Weight: 700},
				ui.Span{Text: word[len(name):], Size: 16, Color: c.Theme().TextMuted},
			).Width(0).Grow(1).Selectable()
		} else {
			ui.Text(c, word).Width(0).Grow(1).FontSize(21).Bold().Selectable()
		}
		a.listen(c, "Pronounce", resultTarget{text: a.source})
	})
}

func (a *app) example(c *ui.Context, target resultTarget) {
	id, text := target.id, target.text
	const inset = 10
	width, _ := c.Size()
	tw, _ := c.MeasureText(0, ui.Span{Text: text, Size: 16})
	// Account for the page and card padding, indent, gap and two targets.
	inline := tw+2*(pagePadding+cardPadding)+inset+6+2*resultTargetSize <= width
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
			a.listen(c, "Listen", target)
			a.copyButton(c, target)
		})
	})
}

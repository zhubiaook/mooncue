package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

const storeKey = "mooncue.settings.v1"

// A result target identifies one control even when two lines have identical text.
type resultTarget struct {
	id   int // Zero for the source, one-based line number for a snippet.
	text string
}

type state struct {
	copied                int
	copiedUntil           time.Time
	speechErrorUntil      time.Time
	cfg, draft            settings
	preview               *settings
	formMessage           string
	results               map[string]string
	request, voice        context.CancelFunc
	audioTarget           resultTarget
	preparing             bool
	pause                 chan bool
	paused                bool
	progress, speechError string
	cacheDir              string
	past                  history
	search, filter        string
	favorites, confirm    bool
	limit                 int
	writes                sync.Mutex
	lastWrite             int
	version               int
}

func (a *app) load() {
	if b, err := mygo.Secrets.Get(storeKey); err == nil {
		var s settings
		if json.Unmarshal(b, &s) == nil && s.validate(s) == nil {
			a.cfg = s
		} else {
			a.cfg.AutoPaste = false
			a.notice = "Check your saved settings."
		}
	} else if err != mygo.ErrSecretNotFound {
		a.cfg.AutoPaste = false
		a.notice = "Could not read Keychain."
	}
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		a.past.dir = dir
		if a.past.load() != nil {
			a.notice = "History could not be opened."
			a.past.dir = ""
		}
	}
	if dir, err := mygo.App.Path(mygo.PathCache); err == nil {
		a.cacheDir = filepath.Join(dir, "speech")
	}
}

func (a *app) persist() {
	if a.past.dir == "" {
		a.notice = "History is unavailable."
		return
	}
	h := a.past
	h.entries = append([]entry(nil), h.entries...)
	a.version++
	v := a.version
	go func() {
		a.writes.Lock()
		defer a.writes.Unlock()
		if v <= a.lastWrite {
			return
		}
		a.lastWrite = v
		if h.save() != nil {
			a.w.Update(func() {
				if v == a.version {
					a.notice = "Could not save history."
				}
			})
		}
	}()
}

func (a *app) record(name, text, output string) {
	if name != ask && a.cfg.SaveHistory {
		a.past.add(name, text, output)
		a.persist()
	}
}

func (a *app) restore(e entry) {
	a.edit(e.Source)
	a.page = ""
	a.complete = true
	a.result = e.Result
	a.action = e.Action
	a.results[e.Action] = e.Result
}

func (a *app) stopVoice() {
	if a.voice != nil {
		a.voice()
		a.voice = nil
	}
	a.audioTarget = resultTarget{}
	a.preparing = false
	a.paused = false
	a.progress = ""
	a.speechError = ""
}

func (a *app) stop() {
	a.copied = 0
	if a.request != nil {
		a.request()
		a.request = nil
	}
	a.stopVoice()
}

func (a *app) run(name string, force bool) {
	text, s := a.source, a.cfg
	busy := a.request != nil || (name != ask && a.voice != nil)
	if strings.TrimSpace(text) == "" || (!force && a.action == name && busy) {
		return
	}
	a.stop()
	a.complete = false
	a.action = name
	a.notice = ""
	a.result = ""
	if name == speak {
		a.say(resultTarget{text: text})
		return
	}
	if cached, ok := a.results[name]; ok && name != ask && !force {
		a.complete = true
		a.result = cached
		return
	}
	if !s.modelReady() {
		a.notice = "Set up a language model to continue."
		return
	}
	if name == lookup && s.Pronounce && s.voiceReady() {
		a.say(resultTarget{text: text})
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.request = cancel
	go func() {
		err := stream(ctx, client, s, name, text, func(delta string) {
			a.w.Update(func() {
				if ctx.Err() == nil {
					a.result += delta
				}
			})
		})
		a.w.Update(func() {
			if ctx.Err() != nil {
				return
			}
			cancel()
			a.request = nil
			if err != nil {
				a.notice = err.Error()
				return
			}
			a.complete = true
			if name == ask {
				return
			}
			a.results[name] = a.result
			a.record(name, text, a.result)
		})
	}()
}

func (a *app) say(target resultTarget) {
	full := a.action == speak
	a.stopVoice()
	a.audioTarget = target
	text := target.text
	s, dir := a.cfg, a.cacheDir
	temporary := a.action == ask
	if !s.voiceReady() {
		a.audioFailure("Set up a voice to listen.")
		return
	}
	opt, err := s.options(!full)
	if err != nil {
		a.audioFailure(err.Error())
		return
	}
	if !full && a.action != lookup {
		opt.count = 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.voice = cancel
	a.preparing = true
	toggle := make(chan bool, 4)
	a.pause = toggle
	a.progress = "Preparing audio…"
	go func() {
		err := play(ctx, s, text, dir, opt, toggle, func(n int) {
			a.w.Update(func() {
				if ctx.Err() == nil {
					a.preparing = false
					a.progress = fmt.Sprintf("Play %d of %d", n, opt.count)
				}
			})
		}, temporary)
		a.w.Update(func() {
			if ctx.Err() != nil {
				return
			}
			a.stopVoice()
			if err != nil {
				a.audioTarget = target
				a.audioFailure(err.Error())
				return
			}
			if full {
				a.result = "Playback complete"
				a.record(speak, text, a.result)
			}
		})
	}()
}

func (a *app) audioFailure(message string) {
	a.speechError = message
	a.speechErrorUntil = time.Now().Add(5 * time.Second)
}

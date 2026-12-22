package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAskPage(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 375, 790)
	tap := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	tap("Ask")
	if !tt.Focused("Question") || tt.HasText("Translate") || !tt.HasText("Send") {
		t.Fatal(tt.Texts())
	}
	tt.Type("temporary")
	a.ready = true
	a.activate()
	tap("Send")
	tap("Open Settings")
	tap("Back")
	if a.source != "temporary" {
		t.Fatal(tt.Texts())
	}
	tap("Clear")
	if a.source != "" {
		t.Fatal("question survived Clear")
	}
	tap("Back")
	tap("Source text")
	tt.Type("Keep this?")
	if suggestion(a.source) == ask || suggestion("Why？") == ask {
		t.Fatal("suggested Ask")
	}
	tap("Ask")
	if a.source != "" {
		t.Fatal("copied Home input")
	}
	tt.Type("Discard me")
	tap("Back")
	if a.source != "Keep this?" {
		t.Fatal(tt.Texts())
	}
	tap("Ask")
	if a.source != "" {
		t.Fatal("question survived Back")
	}
}

func TestTemporaryAnswers(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []struct{ Content string } }
		if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Messages) != 1 {
			t.Error("expected one question")
			return
		}
		fmt.Fprintf(w, "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":%q}}\n\ndata: {\"type\":\"message_stop\"}\n", "Answer "+body.Messages[0].Content)
	}))
	defer server.Close()
	old := client
	client = server.Client()
	defer func() { client = old }()
	for _, save := range []bool{true, false} {
		a := newApp()
		a.cfg.Base = server.URL
		a.cfg.Token = "test"
		a.cfg.Model = "demo"
		a.cfg.SaveHistory = save
		dispatch := make(frames, 10)
		a.w = dispatch
		next := func() func() {
			t.Helper()
			select {
			case fn := <-dispatch:
				return fn
			case <-time.After(2 * time.Second):
				t.Fatal("no update")
				return nil
			}
		}
		a.restore(entry{Action: translate, Source: "Home text", Result: "Saved translation"})
		a.openAsk()
		for _, question := range []string{"first", "second"} {
			a.edit(question)
			a.run(ask, false)
			next()()
			next()()
			if a.result != "Answer "+question || !a.complete || len(a.results) != 1 || len(a.past.entries) != 0 {
				t.Fatal("answer crossed page boundary", a.result, a.results, a.past.entries)
			}
		}
		stopped := false
		a.voice = func() { stopped = true }
		a.run(ask, false)
		if !stopped {
			t.Fatal("Send ignored during playback")
		}
		next()()
		next()()
		a.edit("pending")
		a.run(ask, false)
		delta, done := next(), next()
		a.closeAsk()
		delta()
		done()
		if a.source != "Home text" || a.result != "Saved translation" || a.results[translate] != a.result {
			t.Fatal("Home changed")
		}
	}
}

func TestAskRetryAudio(t *testing.T) {
	texts := make(chan string, 2)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params struct{ Text string } `json:"req_params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		texts <- req.Params.Text
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	old := client
	client = server.Client()
	defer func() { client = old }()
	a := newApp()
	dispatch := make(frames, 4)
	a.w = dispatch
	a.cfg.Endpoint = server.URL
	a.cfg.VoiceKey = "test"
	a.cfg.Resource = "test"
	a.cfg.Voice = "test"
	a.openAsk()
	a.source = "question"
	a.action = ask
	a.result = "test answer"
	a.complete = true
	tt := ui.NewTester(a.view, 393, 820)
	for _, button := range []string{"Listen", "Retry audio"} {
		if err := tt.Click(button); err != nil {
			t.Fatal(err, tt.Texts())
		}
		select {
		case fn := <-dispatch:
			fn()
		case <-time.After(2 * time.Second):
			t.Fatal("missing audio response")
		}
		if text := <-texts; text != "test answer" {
			t.Fatalf("%s sent %q", button, text)
		}
		tt.Frame()
	}
	a.closeAsk()
	if a.audioTarget.text != "" {
		t.Fatal("answer retained after Back")
	}
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStream(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/v1/messages" || r.Header.Get("X-Api-Key") != "test" || !strings.Contains(string(b), "sample") {
			t.Error("invalid request")
		}
		fmt.Fprintln(w, `data: {"type":"content_block_delta","delta":{"text":"Perfect!"}}`)
		if !strings.Contains(string(b), "interrupt") {
			fmt.Fprintln(w, `data: {"type":"message_stop"}`)
		}
	}))
	defer server.Close()
	s := settings{Base: server.URL, Token: "test", Model: "mock"}
	for _, action := range []string{lookup, translate, check, ask} {
		for _, src := range []string{"sample", "sample interrupt"} {
			var out string
			err := stream(context.Background(), server.Client(), s, action, src, func(v string) { out += v })
			if out != "Perfect!" || (err != nil) != (src != "sample") {
				t.Fatal(out, err)
			}
		}
	}
}

func TestSynthesis(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Resource-Id") != "resource" {
			t.Error("missing resource")
		}
		fmt.Fprintln(w, `data: {"code":0,"data":"YWJj"}`)
		fmt.Fprintln(w, `data: {"code":20000000}`)
	}))
	defer server.Close()
	s := defaults()
	s.Endpoint = server.URL
	s.Resource = "resource"
	b, err := synthesize(context.Background(), server.Client(), s, "word")
	if err != nil || string(b) != "abc" {
		t.Fatal(err)
	}
}

func TestIncompleteAudio(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, `{"code":0,"data":"YWJj"}`) }))
	defer server.Close()
	if _, err := synthesize(context.Background(), server.Client(), settings{Endpoint: server.URL}, "word"); err == nil {
		t.Fatal("accepted incomplete synthesis")
	}
}

func TestCommandContracts(t *testing.T) {
	for _, tc := range []struct{ action, input, prompt, first, second string }{
		{translate, "hello", "Translate", "1. \u4f60\u597d", "\n2. \u60a8\u597d"},
		{translate, "\u4f60\u597d", "Translate", "Hello", "\nHi"},
		{check, "It works.", "Check", "Perfect", "!"},
		{check, "I very like it.", "Check", "Use really.", "\nRewrite: I really like it."},
		{lookup, "interface", "Explain", "interface /IPA/ noun", "\nExample: Use an interface.\nRelated: protocol, contract"},
		{ask, "When?", "Answer", "It", " depends."},
	} {
		t.Run(tc.action, func(t *testing.T) {
			delivered := make(chan struct{})
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					System   string
					Messages []struct{ Role, Content string }
					Stream   bool
				}
				if json.NewDecoder(r.Body).Decode(&req) != nil || !req.Stream || !strings.HasPrefix(req.System, tc.prompt) || len(req.Messages) != 1 || req.Messages[0].Content != tc.input || req.Messages[0].Role != "user" {
					t.Error("unexpected message contract")
				}
				fmt.Fprintf(w, "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":%q}}\n\n", tc.first)
				w.(http.Flusher).Flush()
				select {
				case <-delivered:
				case <-time.After(2 * time.Second):
					t.Error("response did not stream")
				}
				fmt.Fprintf(w, "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":%q}}\n\ndata: {\"type\":\"message_stop\"}\n", tc.second)
			}))
			defer server.Close()
			var out string
			err := stream(context.Background(), server.Client(), settings{Base: server.URL}, tc.action, tc.input, func(v string) {
				if out == "" {
					close(delivered)
				}
				out += v
			})
			if err != nil || out != tc.first+tc.second {
				t.Fatal(err, out)
			}
		})
	}
}

type frames chan func()

func (f frames) Update(fn func()) { f <- fn }
func TestSwitchDuringStream(t *testing.T) {
	requests := make(chan string, 10)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ System string }
		json.NewDecoder(r.Body).Decode(&req)
		requests <- req.System
		answer := "Hello"
		if strings.HasPrefix(req.System, "Check") {
			answer = "Perfect!"
		}
		fmt.Fprintf(w, "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":%q}}\n\ndata: {\"type\":\"message_stop\"}\n", answer)
	}))
	defer server.Close()
	old := client
	client = server.Client()
	defer func() { client = old }()
	a := newApp()
	dispatch := make(frames, 10)
	a.w = dispatch
	a.cfg.SaveHistory = false
	a.cfg.Base = server.URL
	a.cfg.Token = "demo"
	a.cfg.Model = "demo"
	a.edit("text")
	next := func() func() {
		t.Helper()
		select {
		case fn := <-dispatch:
			return fn
		case <-time.After(time.Second):
			t.Fatal("lost frame")
			return nil
		}
	}
	a.run(translate, false)
	a.run(translate, false)
	lateDelta, lateDone := next(), next()
	a.run(check, false)
	next()()
	next()()
	lateDelta()
	lateDone()
	if a.result != "Perfect!" || len(requests) != 2 {
		t.Fatalf("stale or duplicate output %q (%d calls)", a.result, len(requests))
	}
	a.run(translate, false)
	next()()
	next()()
	a.run(check, false)
	a.run(translate, false)
	if a.result != "Hello" || len(requests) != 3 {
		t.Fatal("lost cached result")
	}
	a.run(translate, true)
	next()()
	next()()
	if len(requests) != 4 {
		t.Fatal("regenerate did not run")
	}
	a.openAsk()
	a.edit("question")
	a.run(ask, false)
	next()()
	a.stop()
	next()()
	if a.complete || a.result != "Hello" {
		t.Fatal("stopped request completed")
	}
}

package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
	for _, action := range actions[:4] {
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

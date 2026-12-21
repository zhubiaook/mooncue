package main

import (
	"context"
	"testing"
	"time"
)

type counter struct {
	plays int
	end   chan struct{}
}

func (p *counter) Play() { p.plays++; p.end <- struct{}{} }

func (p *counter) Pause() {}

func TestRepeat(t *testing.T) {
	for _, n := range []int{1, 5, 100} {
		p := &counter{end: make(chan struct{}, 1)}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		err := repeat(ctx, p, p.end, playOptions{count: n, gap: time.Millisecond}, nil, func(i int) {})
		cancel()
		if err != nil || p.plays != n {
			t.Fatal(err, p.plays)
		}
	}
}

type manualPlayer struct{ events chan string }

func (p manualPlayer) Play()  { p.events <- "play" }
func (p manualPlayer) Pause() { p.events <- "pause" }

func TestPauseResumeAndStop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p := manualPlayer{make(chan string, 8)}
	end := make(chan struct{}, 1)
	toggle := make(chan bool, 4)
	done := make(chan error, 1)
	go func() {
		done <- repeat(ctx, p, end, playOptions{count: 5, gap: 30 * time.Millisecond}, toggle, func(int) {})
	}()
	want := func(s string) {
		t.Helper()
		select {
		case ev := <-p.events:
			if ev != s {
				t.Fatal(ev)
			}
		case <-ctx.Done():
			t.Fatal("missing " + s)
		}
	}
	want("play")
	toggle <- true
	want("pause")
	toggle <- false
	want("play")
	start := time.Now()
	end <- struct{}{}
	want("play")
	if time.Since(start) < 30*time.Millisecond {
		t.Fatal("skipped interval")
	}
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatal(err)
	}
}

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

func (p *counter) Play()  { p.plays++; p.end <- struct{}{} }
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

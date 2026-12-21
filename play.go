package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"moondemo/modules/playback"
	"runtime"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
)

type player interface {
	Play()
	Pause()
}

// The playback clock lives outside the view so drawing can stop while locked.
func repeat(ctx context.Context, p player, end <-chan struct{}, opts playOptions, toggle <-chan bool, progress func(int)) error {
	for i := 1; i <= opts.count; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		progress(i)
		p.Play()
		if _, real := p.(*audio.Player); real && audio.Err() != nil {
			return errors.New("Audio output is unavailable.")
		}
		playing := true
		for playing {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-end:
				playing = false
			case paused := <-toggle:
				if paused {
					p.Pause()
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-toggle:
						p.Play()
					}
				}
			}
		}
		if i == opts.count {
			break
		}
		left := opts.gap
		for left > 0 {
			start := time.Now()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(left):
				left = 0
			case paused := <-toggle:
				left -= time.Since(start)
				if paused {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-toggle:
					}
				}
			}
		}
	}
	return nil
}

func play(ctx context.Context, s settings, text, dir string, opt playOptions, toggle <-chan bool, progress func(int), fresh bool) error {
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(s.Endpoint+"\x00"+s.Resource+"\x00"+s.Voice+"\x00"+text)))
	var b []byte
	if !fresh {
		b = readClip(dir, key)
	}
	cached := len(b) > 0
	if !cached {
		data, err := synthesize(ctx, client, s, text)
		if err != nil {
			return err
		}
		b = data
	}
	sound, err := audio.DecodeSound(b)
	if err != nil {
		return errors.New("Could not decode speech.")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !cached && !fresh {
		saveClip(dir, key, b, 100_000_000)
	}
	if runtime.GOOS == "ios" {
		session, e := playback.NewSession()
		if e != nil || session.Activate() != nil {
			return errors.New("Could not start the audio session.")
		}
	}
	p := sound.NewPlayer().SetVolume(opt.gain)
	defer p.Close()
	end := make(chan struct{}, 1)
	defer p.OnEnd(func() {
		select {
		case end <- struct{}{}:
		default:
		}
	})()
	return repeat(ctx, p, end, opt, toggle, progress)
}

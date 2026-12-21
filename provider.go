package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var prompts = map[string]string{
	translate: "Translate only between English and Chinese. Detect the source language and give 1 to 3 idiomatic translations in the other language. One translation per line, no numbering, labels or commentary.",
	lookup:    `Explain the English word or phrase in simple English to a programmer. First line: word, IPA, part of speech. Next give numbered meanings and two example sentences per meaning. Include a programming example when applicable. Put each example on its own line starting with "Example: ". End with "Tip: " and one memory trick, then "Related: " and five related terms separated by commas. No other formatting.`,
	check:     `Check English for grammar and naturalness. If already natural and correct, reply exactly Perfect! Otherwise explain the problem briefly in English then give 1 to 3 idiomatic rewrites, each on its own line beginning with "Rewrite: ".`,
	ask:       "Answer briefly and directly in the language of the question unless requested otherwise. Avoid greetings. Only ask for clarification when necessary.",
}

type object = map[string]any

func post(ctx context.Context, h *http.Client, dest, key string, headers map[string]string, body object) (io.ReadCloser, error) {
	if host(dest) == "" {
		return nil, errors.New("Invalid service address.")
	}
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", dest, bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("Invalid service address.")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", key)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := h.Do(req)
	if err != nil {
		return nil, errors.New("Could not reach the service.")
	}
	if resp.StatusCode/100 != 2 {
		resp.Body.Close()
		return nil, fmt.Errorf("Service returned HTTP %d.", resp.StatusCode)
	}
	return resp.Body, nil
}

func stream(ctx context.Context, h *http.Client, s settings, action, text string, emit func(string)) error {
	r, err := post(ctx, h, strings.TrimRight(s.Base, "/")+"/v1/messages", s.Token, map[string]string{"Anthropic-Version": "2023-06-01"}, object{
		"model": s.Model, "stream": true, "max_tokens": 4096, "system": prompts[action] + " Use plain text without Markdown.", "messages": []object{{"role": "user", "content": text}},
	})
	if err != nil {
		return err
	}
	defer r.Close()
	scan := bufio.NewScanner(r)
	scan.Buffer(nil, 2<<20)
	received := false
	for scan.Scan() {
		data, ok := strings.CutPrefix(scan.Text(), "data:")
		if !ok {
			continue
		}
		var event struct {
			Type  string
			Delta struct {
				Text       string
				StopReason string `json:"stop_reason"`
			}
		}
		if json.Unmarshal([]byte(data), &event) != nil || event.Type == "error" || event.Delta.StopReason == "max_tokens" {
			break
		}
		if event.Type == "message_stop" && received {
			return nil
		}
		if event.Type == "content_block_delta" && event.Delta.Text != "" {
			emit(event.Delta.Text)
			received = true
		}
	}
	return errors.New("The response was interrupted.")
}

func synthesize(ctx context.Context, h *http.Client, s settings, text string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var id [16]byte
	rand.Read(id[:])
	r, err := post(ctx, h, s.Endpoint, s.VoiceKey, map[string]string{"X-Api-Resource-Id": s.Resource, "X-Api-Request-Id": fmt.Sprintf("%x", id)}, object{
		"user": object{"uid": "mooncli"}, "req_params": object{"text": text, "speaker": s.Voice, "audio_params": object{"format": "mp3", "sample_rate": 24000}},
	})
	if err != nil {
		return nil, err
	}
	defer r.Close()
	const limit = 32 << 20
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	bad := errors.New("Speech service returned invalid audio.")
	if err != nil || len(raw) > limit {
		return nil, bad
	}
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("data:")) || bytes.HasPrefix(bytes.TrimSpace(raw), []byte("event:")) {
		var frames bytes.Buffer
		for line := range bytes.Lines(raw) {
			if part, ok := bytes.CutPrefix(line, []byte("data:")); ok && strings.TrimSpace(string(part)) != "[DONE]" {
				frames.Write(part)
			}
		}
		raw = frames.Bytes()
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	var sound []byte
	complete := false
	for {
		var frame struct {
			Code int
			Data []byte
		}
		err := d.Decode(&frame)
		if err == io.EOF {
			break
		}
		if err != nil || frame.Code != 0 && frame.Code != 20000000 {
			return nil, bad
		}
		if complete {
			return nil, bad
		}
		complete = frame.Code == 20000000
		sound = append(sound, frame.Data...)
	}
	if !complete || len(sound) == 0 {
		return nil, bad
	}
	return sound, nil
}

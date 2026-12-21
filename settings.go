package main

import (
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const endpoint = "https://openspeech.bytedance.com/api/v3/tts/unidirectional"

type settings struct {
	Base, Token, Model, Endpoint, VoiceKey, Resource, Voice string
	Gain, Count, Gap, PronounceCount                        string
	AutoPaste, Pronounce, SaveHistory                       bool
}

func defaults() settings {
	return settings{Endpoint: endpoint, Gain: "1", Count: "5", Gap: "1", PronounceCount: "1", AutoPaste: true, Pronounce: true, SaveHistory: true}
}

func host(s string) string {
	u, e := url.Parse(s)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || u.Fragment != "" || u.RawQuery != "" {
		return ""
	}
	return strings.ToLower(u.Host)
}

func (s settings) modelReady() bool { return host(s.Base) != "" && s.Token != "" && s.Model != "" }

func (s settings) voiceReady() bool {
	return host(s.Endpoint) != "" && s.VoiceKey != "" && s.Resource != "" && s.Voice != ""
}

type playOptions struct {
	count int
	gap   time.Duration
	gain  float64
}

func (s settings) options(pronounce bool) (playOptions, error) {
	n, e := strconv.Atoi(s.Count)
	gap, e2 := strconv.ParseFloat(s.Gap, 64)
	if pronounce {
		n, e = strconv.Atoi(s.PronounceCount)
		gap = 0
		e2 = nil
	}
	gain, e3 := strconv.ParseFloat(s.Gain, 64)
	if e != nil || e2 != nil || e3 != nil || n < 1 || n > 100 || !(gain >= 0 && gain <= 10) || !(gap >= 0 && gap < float64(math.MaxInt64)/1e9) {
		return playOptions{}, errors.New("Use 1–100 plays, a nonnegative interval and gain from 0 to 10.")
	}
	return playOptions{n, time.Duration(gap * 1e9), gain}, nil
}

func (s settings) normalized() settings {
	if strings.TrimSpace(s.Endpoint) == "" {
		s.Endpoint = endpoint
	}
	return s
}

func validateDestination(address, key, previousAddress, previousKey string) error {
	if address != "" && host(address) == "" {
		return errors.New("Enter a valid HTTPS address.")
	}
	if key != "" && key == previousKey && host(address) != host(previousAddress) {
		return errors.New("Use a new key when changing hosts.")
	}
	return nil
}

func (s settings) validateService(old settings, voice bool) error {
	if voice {
		return validateDestination(s.Endpoint, s.VoiceKey, old.Endpoint, old.VoiceKey)
	}
	return validateDestination(s.Base, s.Token, old.Base, old.Token)
}

func (s settings) validate(old settings) error {
	for _, voice := range []bool{false, true} {
		if err := s.validateService(old, voice); err != nil {
			return err
		}
	}
	if _, err := s.options(false); err != nil {
		return err
	}
	_, err := s.options(true)
	return err
}

func importSettings(data []byte, old settings) (settings, error) {
	var f struct{ Env map[string]string }
	bad := errors.New("Choose a MoonCLI settings.json with complete service details.")
	if json.Unmarshal(data, &f) != nil {
		return old, bad
	}
	v := f.Env
	s := old
	model, voice := false, false
	for k := range v {
		model = model || strings.HasPrefix(k, "ANTHROPIC_")
		voice = voice || strings.HasPrefix(k, "VOLCENGINE_TTS_")
	}
	if !model && !voice {
		return old, bad
	}
	if model {
		s.Base = v["ANTHROPIC_BASE_URL"]
		s.Token = v["ANTHROPIC_AUTH_TOKEN"]
		s.Model = v["ANTHROPIC_MODEL"]
		if !s.modelReady() {
			return old, bad
		}
	}
	if voice {
		s.VoiceKey = v["VOLCENGINE_TTS_API_KEY"]
		s.Resource = v["VOLCENGINE_TTS_RESOURCE_ID"]
		s.Voice = v["VOLCENGINE_TTS_VOICE_TYPE"]
		s.Endpoint = v["VOLCENGINE_TTS_ENDPOINT"]
		if s.Endpoint == "" {
			s.Endpoint = endpoint
		}
		s.Gain = v["VOLCENGINE_TTS_VOLUME"]
		if s.Gain == "" {
			s.Gain = "1"
		}
		if !s.voiceReady() {
			return old, bad
		}
	}
	if err := s.validate(old); err != nil {
		return old, err
	}
	return s, nil
}

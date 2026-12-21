package main

import (
	"testing"
	"time"
)

func TestImport(t *testing.T) {
	s, err := importSettings([]byte(`{"env":{"ANTHROPIC_AUTH_TOKEN":"demo","ANTHROPIC_BASE_URL":"https://example.org","ANTHROPIC_MODEL":"model"}}`), defaults())
	if err != nil || !s.modelReady() || s.voiceReady() {
		t.Fatal(err)
	}
	for _, data := range []string{`{}`, `{"env":{"VOLCENGINE_TTS_VOLUME":"NaN"}}`, `{"env":{"ANTHROPIC_BASE_URL":"https://different.example"}}`} {
		if _, err := importSettings([]byte(data), s); err == nil {
			t.Fatal("accepted invalid import")
		}
	}
}

func TestVoiceOnly(t *testing.T) {
	s, err := importSettings([]byte(`{"env":{"VOLCENGINE_TTS_API_KEY":"dummy","VOLCENGINE_TTS_RESOURCE_ID":"r","VOLCENGINE_TTS_VOICE_TYPE":"v"}}`), defaults())
	if err != nil || !s.voiceReady() || s.modelReady() || s.Endpoint != endpoint {
		t.Fatal(err)
	}
	d := defaults()
	if p, e := d.options(false); e != nil || p.count != 5 || p.gap != time.Second || p.gain != 1 {
		t.Fatal(p, e)
	}
	for _, bad := range []string{"101", "0", "-1", "1.2"} {
		s.Count = bad
		if s.validate(d) == nil {
			t.Fatal(bad)
		}
	}
	s = d
	s.Gap = "0"
	s.Count = "100"
	s.Gain = "10"
	if err := s.validate(d); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"NaN", "Inf", "-1", "10.5"} {
		s.Gain = bad
		if s.validate(d) == nil {
			t.Fatal(bad)
		}
	}
	s = d
	s.Gap = "-1"
	if s.validate(d) == nil {
		t.Fatal("negative gap")
	}
}

func TestIndependentServiceValidation(t *testing.T) {
	s := defaults()
	s.Base = "https://text.example"
	s.Endpoint = "bad"
	s.Count = "101"
	if err := s.validateService(defaults(), false); err != nil {
		t.Fatal(err)
	}
	s.Base = "bad"
	s.Endpoint = ""
	if s.normalized().Endpoint != endpoint || s.normalized().validateService(defaults(), true) != nil {
		t.Fatal("default speech endpoint unavailable")
	}
	s = defaults()
	s.Base = "https://text.example"
	s.Token = "demo"
	d := s
	d.Base = "https://other.example"
	if d.validateService(s, false) == nil {
		t.Fatal("attempted to reuse a credential with another host")
	}
}

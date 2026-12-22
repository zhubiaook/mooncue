package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMoonCueIdentity(t *testing.T) {
	data, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ Name, Identifier string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if config.Name != "MoonCue" || config.Identifier != "com.slynxes.mooncue" {
		t.Errorf("unexpected base identity: %+v", config)
	}
	if storeKey != "mooncue.settings.v1" {
		t.Errorf("unexpected settings key %q", storeKey)
	}
	a := newApp()
	a.loading = true
	tt := ui.NewTester(a.view, 393, 852)
	if !tt.HasText("Opening MoonCue…") {
		t.Error(tt.Texts())
	}
	a.loading = false
	tt.Frame()
	if err := tt.Click("Settings"); err != nil || !tt.HasText("Import from MoonCLI") {
		t.Fatal("missing MoonCLI import", err)
	}
}

package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPersonalizationDefaultsWhenMissing(t *testing.T) {
	isolateConfigDir(t)
	app := &App{}

	got := app.GetPersonalizationSettings()
	want := PersonalizationSettings{
		Style:         PersonalizationStyleDefault,
		Friendliness:  PersonalizationLevelDefault,
		Enthusiasm:    PersonalizationLevelDefault,
		Emoji:         PersonalizationLevelDefault,
		Visualization: PersonalizationLevelDefault,
		HeadingsLists: PersonalizationLevelDefault,
	}
	if got != want {
		t.Fatalf("GetPersonalizationSettings() = %#v, want %#v", got, want)
	}
}

func TestPersonalizationDefaultsWhenStoredPartial(t *testing.T) {
	isolateConfigDir(t)
	writePersonalizationConfig(t, `{"personalization":{}}`)
	app := &App{}

	got := app.GetPersonalizationSettings()
	want := PersonalizationSettings{
		Style:         PersonalizationStyleDefault,
		Friendliness:  PersonalizationLevelDefault,
		Enthusiasm:    PersonalizationLevelDefault,
		Emoji:         PersonalizationLevelDefault,
		Visualization: PersonalizationLevelDefault,
		HeadingsLists: PersonalizationLevelDefault,
	}
	if got != want {
		t.Fatalf("GetPersonalizationSettings() = %#v, want %#v", got, want)
	}
}

func TestPersonalizationDefaultsWhenStoredInvalid(t *testing.T) {
	isolateConfigDir(t)
	writePersonalizationConfig(t, `{"personalization":{"style":"unknown","friendliness":"enhanced","enthusiasm":"reduced","emoji":"enhanced","visualization":"reduced","headingsLists":"enhanced"}}`)
	app := &App{}

	got := app.GetPersonalizationSettings()
	want := PersonalizationSettings{
		Style:         PersonalizationStyleDefault,
		Friendliness:  PersonalizationLevelDefault,
		Enthusiasm:    PersonalizationLevelDefault,
		Emoji:         PersonalizationLevelDefault,
		Visualization: PersonalizationLevelDefault,
		HeadingsLists: PersonalizationLevelDefault,
	}
	if got != want {
		t.Fatalf("GetPersonalizationSettings() = %#v, want %#v", got, want)
	}
}

func TestPersonalizationSaveRoundTrip(t *testing.T) {
	isolateConfigDir(t)
	app := &App{}
	want := PersonalizationSettings{
		Style:         PersonalizationStyleImaginative,
		Friendliness:  PersonalizationLevelReduced,
		Enthusiasm:    PersonalizationLevelEnhanced,
		Emoji:         PersonalizationLevelReduced,
		Visualization: PersonalizationLevelEnhanced,
		HeadingsLists: PersonalizationLevelReduced,
	}

	got, err := app.SavePersonalizationSettings(want)
	if err != nil {
		t.Fatalf("SavePersonalizationSettings() error = %v", err)
	}
	if got != want {
		t.Fatalf("SavePersonalizationSettings() = %#v, want %#v", got, want)
	}
	if got = app.GetPersonalizationSettings(); got != want {
		t.Fatalf("GetPersonalizationSettings() = %#v, want %#v", got, want)
	}
}

func writePersonalizationConfig(t *testing.T, raw string) {
	t.Helper()
	path, err := desktopConfigPath()
	if err != nil {
		t.Fatalf("desktopConfigPath() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}

func TestPersonalizationRejectsUnknownValues(t *testing.T) {
	isolateConfigDir(t)
	app := &App{}
	original := PersonalizationSettings{
		Style:         PersonalizationStyleFriendly,
		Friendliness:  PersonalizationLevelEnhanced,
		Enthusiasm:    PersonalizationLevelDefault,
		Emoji:         PersonalizationLevelReduced,
		Visualization: PersonalizationLevelEnhanced,
		HeadingsLists: PersonalizationLevelDefault,
	}
	if _, err := app.SavePersonalizationSettings(original); err != nil {
		t.Fatalf("seed SavePersonalizationSettings() error = %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*PersonalizationSettings)
	}{
		{"style", func(v *PersonalizationSettings) { v.Style = "unknown" }},
		{"friendliness", func(v *PersonalizationSettings) { v.Friendliness = "unknown" }},
		{"enthusiasm", func(v *PersonalizationSettings) { v.Enthusiasm = "unknown" }},
		{"emoji", func(v *PersonalizationSettings) { v.Emoji = "unknown" }},
		{"visualization", func(v *PersonalizationSettings) { v.Visualization = "unknown" }},
		{"headingsLists", func(v *PersonalizationSettings) { v.HeadingsLists = "unknown" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invalid := original
			tt.mutate(&invalid)

			if _, err := app.SavePersonalizationSettings(invalid); err == nil {
				t.Fatal("SavePersonalizationSettings() error = nil, want rejection")
			}
			if got := app.GetPersonalizationSettings(); got != original {
				t.Fatalf("GetPersonalizationSettings() = %#v, want unchanged %#v", got, original)
			}
		})
	}
}

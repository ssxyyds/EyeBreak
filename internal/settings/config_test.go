package settings

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsWithoutWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-created", "settings.json")
	got, err := Load(path, "")
	if err != nil || got != Default() {
		t.Fatalf("load: %+v, %v", got, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("load wrote a file: %v", err)
	}
}

func TestLegacyMigrationAndNativePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name, contents string
		want           Config
	}{
		{"tauri", `{"version":1,"workIntervalMinutes":35,"breakDurationSeconds":40,"enablePopup":true,"strictMode":true}`, Config{35, 40}},
		{"python", `{"interval":"27","show_dialog":true}`, Config{27, 20}},
		{"out_of_bounds", `{"workIntervalMinutes":0,"breakDurationSeconds":1000}`, Config{1, 300}},
		{"wrong_types", `{"workIntervalMinutes":false,"breakDurationSeconds":null}`, Default()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			legacy := filepath.Join(dir, ".eyebreak.json")
			current := filepath.Join(dir, "native", "settings.json")
			if err := os.WriteFile(legacy, []byte(tc.contents), 0600); err != nil {
				t.Fatal(err)
			}
			if got, err := Load(current, legacy); got != tc.want || err != nil {
				t.Fatalf("migration: %+v, %v", got, err)
			}
			pref := Config{45, 25}
			if err := Save(current, pref); err != nil {
				t.Fatal(err)
			}
			if got, err := Load(current, legacy); got != pref || err != nil {
				t.Fatalf("native: %+v, %v", got, err)
			}
			if raw, err := os.ReadFile(legacy); string(raw) != tc.contents || err != nil {
				t.Fatalf("changed legacy settings: %q, %v", raw, err)
			}
		})
	}
}

func TestSaveReplacesFileAndRejectsInvalidInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, cfg := range []Config{{17, 23}, {180, 300}, {1, 5}} {
		if err := Save(path, cfg); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path, ""); got != cfg || err != nil {
			t.Fatalf("round-trip: %+v, %v", got, err)
		}
	}
	if err := Save(path, Config{}); err == nil {
		t.Fatal("invalid config saved")
	}
	if got, err := Load(path, ""); got != (Config{1, 5}) || err != nil {
		t.Fatalf("invalid config replaced a valid file: %+v %v", got, err)
	}
}

func TestMalformedNativeFileIsLeftIntact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, old := range []string{"null", "[1]", `{"intervalMinutes":999}`, "{broken"} {
		if err := os.WriteFile(path, []byte(old), 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path, ""); got != Default() || err == nil {
			t.Fatalf("load: %+v %v", got, err)
		}
		if raw, err := os.ReadFile(path); string(raw) != old || err != nil {
			t.Fatalf("corrupt file was overwritten: %q, %v", raw, err)
		}
	}
}

// Package settings stores the native app's preferences and reads legacy settings.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

const (
	MinInterval = 1
	MaxInterval = 180
	MinBreak    = 5
	MaxBreak    = 300
)

type Config struct {
	IntervalMinutes int `json:"intervalMinutes"`
	BreakSeconds    int `json:"breakSeconds"`
}

func Default() Config { return Config{IntervalMinutes: 20, BreakSeconds: 20} }

func (c Config) Validate() error {
	if c.IntervalMinutes < MinInterval || c.IntervalMinutes > MaxInterval {
		return errors.New("提醒间隔请输入 1–180 分钟。")
	}
	if c.BreakSeconds < MinBreak || c.BreakSeconds > MaxBreak {
		return errors.New("休息时长请输入 5–300 秒。")
	}
	return nil
}

// Paths returns a per-user settings location and the read-only migration source.
func Paths() (current, legacy string, err error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, err = os.UserConfigDir()
		if err != nil {
			return "", "", err
		}
	}
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		legacy = filepath.Join(home, ".eyebreak.json")
	}
	return filepath.Join(base, "EyeBreak", "settings.json"), legacy, nil
}

// Load never writes either file. A malformed native file is reported alongside
// the defaults, so the app can still run and the user can explicitly replace it.
func Load(current, legacy string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(current)
	if err == nil {
		if err = jsonObject(data, &cfg); err != nil {
			return Default(), err
		}
		if err = cfg.Validate(); err != nil {
			return Default(), err
		}
		return cfg, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return cfg, err
	}
	if legacy == "" {
		return cfg, nil
	}
	data, err = os.ReadFile(legacy)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	return migrate(data)
}

func jsonObject(data []byte, dest any) error {
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}))
	if len(data) == 0 || data[0] != '{' {
		return errors.New("settings are not a JSON object")
	}
	return json.Unmarshal(data, dest)
}

func migrate(data []byte) (Config, error) {
	var fields struct {
		Interval      json.RawMessage `json:"interval"`
		WorkInterval  json.RawMessage `json:"workIntervalMinutes"`
		BreakDuration json.RawMessage `json:"breakDurationSeconds"`
	}
	cfg := Default()
	if err := jsonObject(data, &fields); err != nil {
		return cfg, err
	}
	interval := fields.WorkInterval
	if len(interval) == 0 {
		interval = fields.Interval
	}
	cfg.IntervalMinutes = oldNumber(interval, cfg.IntervalMinutes, MinInterval, MaxInterval)
	cfg.BreakSeconds = oldNumber(fields.BreakDuration, cfg.BreakSeconds, MinBreak, MaxBreak)
	return cfg, nil
}

func oldNumber(raw json.RawMessage, fallback, low, high int) int {
	if len(raw) == 0 {
		return fallback
	}
	var text string
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &text); err != nil {
			return fallback
		}
	} else {
		text = string(raw)
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return fallback
	}
	return min(high, max(low, value))
}

func Save(path string, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(append(data, '\n'))
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace settings: %w", err)
	}
	return nil
}

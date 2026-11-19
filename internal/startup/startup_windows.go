// Package startup controls the current user's Windows sign-in registration.
package startup

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const valueName = "EyeBreak"

// Registered reports whether the entry points to this build's on-disk path.
// Windows' own startup settings can independently block a registered app.
func Registered(executable string) (bool, error) { return registered(runKey, executable) }

func Set(executable string, enabled bool) error { return set(runKey, executable, enabled) }

func command(executable string) (string, error) {
	if !filepath.IsAbs(executable) || strings.ContainsAny(executable, "\"\x00") {
		return "", errors.New("invalid executable path")
	}
	cmd := `"` + filepath.Clean(executable) + `" --background`
	if len(utf16.Encode([]rune(cmd))) >= 260 {
		return "", errors.New("startup command is too long")
	}
	return cmd, nil
}

func registered(keyPath, executable string) (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer key.Close()
	value, valueType, err := key.GetStringValue(valueName)
	if errors.Is(err, registry.ErrNotExist) || errors.Is(err, registry.ErrUnexpectedType) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	cmd, err := command(executable)
	if err != nil {
		return false, err
	}
	return valueType == registry.SZ && strings.EqualFold(value, cmd), nil
}

func set(keyPath, executable string, enabled bool) error {
	if !enabled {
		key, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer key.Close()
		if err := key.DeleteValue(valueName); !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	cmd, err := command(executable)
	if err != nil {
		return err
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open startup key: %w", err)
	}
	defer key.Close()
	return key.SetStringValue(valueName, cmd)
}

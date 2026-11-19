package startup

import (
	"crypto/rand"
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

const testExecutable = `C:\Program Files\护眼工具\EyeBreak.exe`
const testCommand = `"C:\Program Files\护眼工具\EyeBreak.exe" --background`

func TestCommandQuotesExecutable(t *testing.T) {
	if got, err := command(testExecutable); got != testCommand || err != nil {
		t.Fatalf("command: %q, %v", got, err)
	}
	for _, bad := range []string{"EyeBreak.exe", `C:\bad"name.exe`, `C:\` + strings.Repeat("a", 260)} {
		if _, err := command(bad); err == nil {
			t.Fatalf("accepted invalid path %q", bad)
		}
	}
}

func TestRegistryRegistration(t *testing.T) {
	// Verify the real Windows APIs without changing the user's Run key.
	keyPath := `Software\EyeBreak-Test-` + rand.Text()
	t.Cleanup(func() {
		if err := registry.DeleteKey(registry.CURRENT_USER, keyPath); err != nil && !errors.Is(err, registry.ErrNotExist) {
			t.Error(err)
		}
	})
	for _, enabled := range []bool{false, true, true, false, false} {
		if err := set(keyPath, testExecutable, enabled); err != nil {
			t.Fatal(err)
		}
		if got, err := registered(keyPath, testExecutable); got != enabled || err != nil {
			t.Fatalf("registered: %v, %v; want %v", got, err, enabled)
		}
		if enabled {
			if got, err := registered(keyPath, `C:\Elsewhere\EyeBreak.exe`); got || err != nil {
				t.Fatalf("wrong executable reported as registered: %v %v", got, err)
			}
			key, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.QUERY_VALUE)
			if err != nil {
				t.Fatal(err)
			}
			value, typ, err := key.GetStringValue(valueName)
			key.Close()
			if value != testCommand || typ != registry.SZ || err != nil {
				t.Fatalf("entry: %q, %v, %v", value, typ, err)
			}
		}
	}
}

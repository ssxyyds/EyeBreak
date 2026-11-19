package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ssxyyds/EyeBreak/internal/reminder"
	"github.com/ssxyyds/EyeBreak/internal/settings"
)

func testPanel(t *testing.T) *app {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	instance, _, _ := pGetModuleHandle.Call(0)
	if err := windowClass(instance, 0, panelClass, panelCallback, colorWindow+1); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wide(panelClass))), instance)
	})
	tray, err := createWindow(0, wsPopup, "STATIC", "", 0, 0, 0, 0, 0, 0, instance)
	if err != nil {
		t.Fatal(err)
	}
	// The fixture is hidden. It has a real message target but no Explorer icon
	// or writable autostart entry, and all writes use a temporary config path.
	a := &app{instance: instance, tray: tray, hasTray: true, executable: "relative-test.exe",
		cfg: settings.Default(), configPath: filepath.Join(t.TempDir(), "settings.json")}
	a.schedule = reminder.New(time.Now(), a.interval())
	active = a
	t.Cleanup(func() { a.hasTray = false; a.close(); active = nil })
	if err := a.createPanel(); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestPanelCommitsOnEnterBlurAndClose(t *testing.T) {
	a := testPanel(t)
	p := a.panel
	interval, duration := p.controls[idInterval], p.controls[idBreak]
	read := func(want settings.Config) {
		t.Helper()
		if got, err := settings.Load(a.configPath, ""); err != nil || got != want || a.cfg != want {
			t.Fatalf("stored %v, active %v, err %v; want %v", got, a.cfg, err, want)
		}
	}
	setText(interval, "45")
	if _, err := os.Stat(a.configPath); !os.IsNotExist(err) {
		t.Fatalf("editing wrote to disk before commit: %v", err)
	}
	m := msg{Hwnd: interval, Message: 0x0100, WParam: 0x0d} // WM_KEYDOWN / VK_RETURN
	if !a.handlePanelMessage(&m) {
		t.Fatal("Enter did not commit the input")
	}
	read(settings.Config{IntervalMinutes: 45, BreakSeconds: 20})
	if remaining := a.schedule.Remaining(time.Now()); remaining < 44*time.Minute || remaining > 45*time.Minute {
		t.Fatalf("updating the interval left %s", remaining)
	}

	deadline := a.schedule.Deadline()
	setText(duration, "30")
	pSendMessage.Call(p.hwnd, wmCommand, 0x0200<<16|idBreak, duration) // EN_KILLFOCUS
	read(settings.Config{IntervalMinutes: 45, BreakSeconds: 30})
	if a.schedule.Deadline() != deadline {
		t.Fatal("changing break duration moved the reminder deadline")
	}

	setText(interval, "0")
	pSendMessage.Call(p.hwnd, wmClose, 0, 0)
	if a.panel != p || getText(interval) != "45" || !strings.Contains(p.feedback, "1–180") {
		t.Fatal("an invalid interval was not reverted with inline feedback")
	}
	read(settings.Config{IntervalMinutes: 45, BreakSeconds: 30})

	setText(interval, "180")
	pSendMessage.Call(p.hwnd, wmClose, 0, 0)
	if a.panel != nil || a.tray == 0 {
		t.Fatal("closing settings should destroy the panel and keep the tray")
	}
	read(settings.Config{IntervalMinutes: 180, BreakSeconds: 30})
}

func TestPanelRecoversFromSaveAndStartupErrors(t *testing.T) {
	a := testPanel(t)
	p := a.panel
	a.configPath = t.TempDir() // A directory cannot be replaced by the config file.
	setText(p.controls[idBreak], "60")
	if a.commitPanel() || a.cfg != settings.Default() || getText(p.controls[idBreak]) != "20" ||
		!strings.Contains(p.feedback, "无法保存") {
		t.Fatal("failed write did not restore the last saved value")
	}

	// The relative fixture path fails before any write to the Run registry key.
	p.startupRegistered, p.startupUnknown = false, false
	p.checkStartup(true)
	a.changeStartup()
	checked, _, _ := pSendMessage.Call(p.controls[idStartup], 0x00f0, 0, 0)
	if checked != 0 || p.startupRegistered || !strings.Contains(p.feedback, "无法更改") {
		t.Fatal("failed startup registration did not restore the checkbox")
	}
}

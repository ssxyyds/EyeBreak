package main

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ssxyyds/EyeBreak/internal/reminder"
	"golang.org/x/sys/windows"
)

func TestWin32ABILayout(t *testing.T) {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		t.Skip("release builds are 64-bit")
	}
	if got := unsafe.Sizeof(notifyIconData{}); got != 976 {
		t.Fatalf("NOTIFYICONDATAW size = %d", got)
	}
	if got := unsafe.Sizeof(wndClass{}); got != 80 {
		t.Fatalf("WNDCLASSEXW size = %d", got)
	}
	if got := unsafe.Sizeof(msg{}); got != 48 {
		t.Fatalf("MSG size = %d", got)
	}
	if got := unsafe.Sizeof(paintStruct{}); got != 72 {
		t.Fatalf("PAINTSTRUCT size = %d", got)
	}
	if got := unsafe.Sizeof(customDraw{}); got != 80 {
		t.Fatalf("NMCUSTOMDRAW size = %d", got)
	}
}

func TestCountdownRounding(t *testing.T) {
	for _, tt := range []struct {
		value time.Duration
		want  string
	}{
		{-time.Second, "00:00"}, {time.Millisecond, "00:01"}, {19*time.Minute + 59*time.Second + time.Millisecond, "20:00"},
		{179*time.Minute + 30*time.Second, "2:59:30"},
	} {
		if got := formatRemaining(tt.value); got != tt.want {
			t.Errorf("remaining %s = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestPanelControlsFitAndHaveUniqueIDs(t *testing.T) {
	seen := map[uintptr]bool{}
	for i, c := range layout {
		if c.x < 0 || c.y < 0 || c.w <= 0 || c.h <= 0 || c.x+c.w > panelWidth || c.y+c.h > panelHeight {
			t.Errorf("control %d overflows the panel", c.id)
		}
		if seen[c.id] {
			t.Errorf("duplicate control ID: %d", c.id)
		}
		seen[c.id] = true
		for _, other := range layout[:i] {
			if c.x < other.x+other.w && other.x < c.x+c.w && c.y < other.y+other.h && other.y < c.y+c.h {
				t.Errorf("controls %d and %d overlap", c.id, other.id)
			}
		}
		if c.id == idInterval || c.id == idBreak {
			box := fieldBox(c.id)
			if c.x <= box.Left || c.y <= box.Top || c.x+c.w >= box.Right || c.y+c.h >= box.Bottom {
				t.Errorf("edit %d must fit inside its border", c.id)
			}
		}
	}
}

func TestSessionAndPowerMessages(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const className = "EyeBreak.Native.TestSession"
	instance, _, _ := pGetModuleHandle.Call(0)
	if err := windowClass(instance, 0, className, trayCallback, 0); err != nil {
		t.Fatal(err)
	}
	defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wide(className))), instance)
	hwnd, err := createWindow(0, wsPopup, className, "", 0, 0, 0, 0, 0, 0, instance)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{tray: hwnd, schedule: reminder.New(time.Now(), 20*time.Minute)}
	active = a
	defer func() { a.close(); active = nil }()
	check := func(msg, event uintptr, scheduled bool) {
		t.Helper()
		pSendMessage.Call(hwnd, msg, event, 0)
		if got := !a.schedule.Deadline().IsZero(); got != scheduled {
			t.Fatalf("message %x event %d: scheduled %v, want %v", msg, event, got, scheduled)
		}
	}
	a.schedule.Snooze(time.Now())
	check(wmWTSSessionChange, 7, false) // Lock.
	check(wmPowerBroadcast, 4, false)   // Suspend while locked.
	check(wmPowerBroadcast, 18, false)  // Automatic wake must not bypass the lock.
	check(wmWTSSessionChange, 8, true)  // Unlock.
	if remain := a.schedule.Remaining(time.Now()); remain < 19*time.Minute {
		t.Fatal("unlock did not restart the work interval")
	}
	a.togglePause()
	check(wmPowerBroadcast, 4, false)
	check(wmPowerBroadcast, 18, false)
	if !a.schedule.Paused() {
		t.Fatal("wake canceled a manual pause")
	}
}

func TestProgressClampsToTrack(t *testing.T) {
	for _, tc := range []struct {
		remaining, interval time.Duration
		want                int32
	}{
		{time.Minute, 0, 0},
		{-time.Second, time.Minute, 0},
		{3 * time.Minute, 2 * time.Minute, 304},
		{5 * time.Minute, 20 * time.Minute, 76},
	} {
		if got := progressWidth(tc.remaining, tc.interval, 304); got != tc.want {
			t.Errorf("progress %s / %s = %d, want %d", tc.remaining, tc.interval, got, tc.want)
		}
	}
}

func TestReminderNoticeIsQuietAndNotQueued(t *testing.T) {
	d := reminderNotice(notifyIconData{Hwnd: 42, ID: 1}, 25)
	if d.Hwnd != 42 || d.ID != 1 || d.Flags != nifInfo|nifRealtime {
		t.Fatalf("notification target or flags changed: HWND=%d ID=%d flags=%#x", d.Hwnd, d.ID, d.Flags)
	}
	if d.InfoFlags != niifInfo|niifNoSound|niifRespectQuietTime {
		t.Fatalf("notification info flags = %#x", d.InfoFlags)
	}
	if title := windows.UTF16ToString(d.InfoTitle[:]); title == "" {
		t.Fatal("missing notification title")
	}
	if body := windows.UTF16ToString(d.Info[:]); !strings.Contains(body, "25 秒") {
		t.Errorf("notification did not use the configured duration: %q", body)
	}
}

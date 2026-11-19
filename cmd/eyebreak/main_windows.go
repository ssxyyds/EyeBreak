package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"
	"unsafe"

	"github.com/ssxyyds/EyeBreak/internal/reminder"
	"github.com/ssxyyds/EyeBreak/internal/settings"
	"golang.org/x/sys/windows"
)

const (
	instanceName  = `Local\EyeBreak.app.eyebreak.desktop.Native`
	trayClass     = "EyeBreak.Native.Tray"
	panelClass    = "EyeBreak.Native.Settings"
	wakeReminder  = 1
	wakeTrayRetry = 2
)

var (
	// Win32 callbacks and all application state live on the Win32 message thread.
	active        *app
	trayCallback  = windows.NewCallback(trayWindowProc)
	panelCallback = windows.NewCallback(panelWindowProc)
)

type app struct {
	instance, icon, tray, taskbarCreated   uintptr
	panel                                  *panel
	executable, configPath                 string
	cfg                                    settings.Config
	configWarning                          bool
	schedule                               reminder.Schedule
	locked, disconnected, suspended        bool
	watchingSession, hasTray, trayVersion4 bool
	trayAttempts                           int
}

func main() {
	runtime.LockOSThread()
	background := len(os.Args) == 2 && os.Args[1] == "--background"
	if err := run(background); err != nil {
		fmt.Fprintln(os.Stderr, "EyeBreak:", err)
		if !background {
			showError(err)
		}
		os.Exit(1)
	}
}

func run(background bool) error {
	lock, err := windows.CreateMutex(nil, false, wide(instanceName))
	if lock != 0 {
		defer windows.CloseHandle(lock)
	}
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if !background {
			askExistingInstance()
		}
		return nil
	}
	if err != nil {
		return err
	}
	current, legacy, err := settings.Paths()
	if err != nil {
		return err
	}
	cfg, configErr := settings.Load(current, legacy)
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	instance, _, err := pGetModuleHandle.Call(0)
	if instance == 0 {
		return winError("GetModuleHandleW", err)
	}
	// Resource 1 comes from winres.json; the fallback also permits a plain go run.
	icon, _, _ := pLoadIcon.Call(instance, 1)
	if icon == 0 {
		icon, _, _ = pLoadIcon.Call(0, 32512)
	}
	broadcast, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	if err := windowClass(instance, icon, trayClass, trayCallback, 0); err != nil {
		return err
	}
	if err := windowClass(instance, icon, panelClass, panelCallback, colorWindow+1); err != nil {
		return err
	}

	a := &app{instance: instance, icon: icon, taskbarCreated: broadcast, executable: exe,
		cfg: cfg, configPath: current, configWarning: configErr != nil}
	a.schedule = reminder.New(time.Now(), a.interval())
	active = a
	defer func() { active = nil }()
	defer a.close()
	a.tray, err = createWindow(0, wsPopup, trayClass, "", 0, 0, 0, 0, 0, 0, instance)
	if err != nil {
		return err
	}
	// This is a hidden top-level window, not HWND_MESSAGE: Windows sends power
	// and Explorer broadcasts to top-level windows only.
	ok, _, _ := pWTSRegister.Call(a.tray, 0) // NOTIFY_FOR_THIS_SESSION
	a.watchingSession = ok != 0
	a.readSessionState()
	a.schedule.SetAvailable(time.Now(), a.available())
	if err := a.armReminder(); err != nil {
		return err
	}
	a.tryAddTray()
	if !background {
		if err := a.openPanel(); err != nil {
			return err
		}
	}
	for {
		var m msg
		ret, _, err := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		switch int32(ret) {
		case 0:
			return nil
		case -1:
			return winError("GetMessageW", err)
		}
		if a.handlePanelMessage(&m) {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func askExistingInstance() {
	// A second launch can occur between mutex acquisition and window creation.
	for range 16 {
		hwnd, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(wide(trayClass))), 0)
		if hwnd != 0 {
			var pid uint32
			pGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
			if pid != 0 {
				pAllowSetForegroundWindow.Call(uintptr(pid))
			}
			pPostMessage.Call(hwnd, wmShowPanel, 0, 0)
			return
		}
		time.Sleep(60 * time.Millisecond)
	}
}

func (a *app) close() {
	if a.panel != nil {
		pDestroyWindow.Call(a.panel.hwnd)
	}
	if a.tray == 0 {
		return
	}
	pKillTimer.Call(a.tray, wakeReminder)
	pKillTimer.Call(a.tray, wakeTrayRetry)
	if a.watchingSession {
		pWTSUnregister.Call(a.tray)
	}
	a.deleteTray()
	pDestroyWindow.Call(a.tray)
}

func (a *app) interval() time.Duration { return time.Duration(a.cfg.IntervalMinutes) * time.Minute }
func (a *app) available() bool         { return !a.locked && !a.disconnected && !a.suspended }

func (a *app) armReminder() error {
	pKillTimer.Call(a.tray, wakeReminder)
	if due := a.schedule.Deadline(); !due.IsZero() {
		ms := (time.Until(due) + time.Millisecond - 1) / time.Millisecond
		ok, _, err := pSetTimer.Call(a.tray, wakeReminder, uintptr(max(10, ms)), 0)
		if ok == 0 {
			return winError("SetTimer", err)
		}
	}
	return nil
}

func (a *app) applySchedule() {
	err := a.armReminder()
	a.updatePanel(time.Now())
	if err != nil && a.panel != nil {
		a.panel.say("无法安排提醒，请重新启动 EyeBreak。")
	}
}

func (a *app) syncSession() {
	a.schedule.SetAvailable(time.Now(), a.available())
	a.applySchedule()
}

func (a *app) readSessionState() {
	// WTSINFOEXW level 1 begins with the level, 4 bytes of alignment, then
	// SessionId, SessionState, SessionFlags (Win10/11 x64 and ARM64).
	var data *struct {
		Level, _                uint32
		SessionID, State, Flags uint32
	}
	var size uint32
	const wtsInfoEx = 25
	ok, _, _ := pWTSQuerySession.Call(0, uintptr(^uint32(0)), wtsInfoEx,
		uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&size)))
	if ok != 0 && data != nil {
		defer pWTSFreeMemory.Call(uintptr(unsafe.Pointer(data)))
		if size >= uint32(unsafe.Sizeof(*data)) && data.Level == 1 {
			a.locked = data.Flags == 0       // WTS_SESSIONSTATE_LOCK
			a.disconnected = data.State == 4 // WTSDisconnected
		}
	}
}

func (a *app) togglePause() {
	now := time.Now()
	if a.schedule.Paused() {
		a.schedule.Resume(now)
	} else {
		a.schedule.Pause(now)
	}
	a.applySchedule()
}

func (a *app) snooze() {
	if a.schedule.Snooze(time.Now()) {
		a.applySchedule()
	}
}

func trayWindowProc(hwnd, message, wparam, lparam uintptr) uintptr {
	a := active
	if a != nil && a.tray == hwnd {
		switch message {
		case wmTrayEvent:
			a.trayEvent(lparam)
			return 0
		case wmShowPanel:
			if err := a.openPanel(); err != nil {
				showError(err)
			}
			return 0
		case wmTimer:
			switch wparam {
			case wakeReminder:
				pKillTimer.Call(hwnd, wakeReminder)
				due := a.schedule.Due(time.Now())
				a.applySchedule()
				if due {
					a.showReminder()
				}
			case wakeTrayRetry:
				a.tryAddTray()
			}
			return 0
		case wmPowerBroadcast:
			switch wparam {
			case 4: // PBT_APMSUSPEND
				a.suspended = true
				a.syncSession()
			case 18: // PBT_APMRESUMEAUTOMATIC (also sent on user-initiated wake)
				a.suspended = false
				a.schedule.Restart(time.Now())
				a.syncSession()
			case 7: // PBT_APMRESUMESUSPEND, if automatic resume was not delivered
				if a.suspended {
					a.suspended = false
					a.syncSession()
				}
			}
			return 1
		case wmWTSSessionChange:
			switch wparam {
			case 7:
				a.locked = true
			case 8:
				a.locked = false
			case 2, 4:
				a.disconnected = true
			case 1, 3:
				a.disconnected = false
			default:
				return 0
			}
			a.syncSession()
			return 0
		case wmTimeChange:
			a.schedule.Restart(time.Now())
			a.applySchedule()
			return 0
		case wmQueryEndSession:
			return 1
		case wmEndSession:
			if wparam != 0 {
				pPostQuitMessage.Call(0)
			}
			return 0
		case wmClose:
			pPostQuitMessage.Call(0)
			return 0
		default:
			if message == a.taskbarCreated && message != 0 {
				a.hasTray, a.trayVersion4, a.trayAttempts = false, false, 0
				if !a.watchingSession {
					ok, _, _ := pWTSRegister.Call(hwnd, 0)
					a.watchingSession = ok != 0
					a.readSessionState()
					a.syncSession()
				}
				a.tryAddTray()
				return 0
			}
		}
	}
	ret, _, _ := pDefWindowProc.Call(hwnd, message, wparam, lparam)
	return ret
}

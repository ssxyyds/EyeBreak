package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	nimAdd               = 0
	nimModify            = 1
	nimDelete            = 2
	nimSetFocus          = 3
	nimSetVersion        = 4
	nifMessage           = 0x01
	nifIcon              = 0x02
	nifTip               = 0x04
	nifInfo              = 0x10
	nifRealtime          = 0x40
	nifShowTip           = 0x80
	niifInfo             = 0x01
	niifNoSound          = 0x10
	niifRespectQuietTime = 0x80
	ninSelect            = 0x0400
	ninKeySelect         = 0x0401
)

const (
	menuShow = 5001 + iota
	menuSnooze
	menuPause
	menuExit
)

// notifyIconData is the full NOTIFYICONDATAW layout, including the
// uTimeout/uVersion union and the Windows 7+ balloon-icon member.
type notifyIconData struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	TimeoutOrVersion    uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                windows.GUID
	BalloonIcon         uintptr
}

func (a *app) iconData() notifyIconData {
	return notifyIconData{Size: uint32(unsafe.Sizeof(notifyIconData{})), Hwnd: a.tray, ID: 1}
}

func notifyIcon(op uintptr, data *notifyIconData) bool {
	ok, _, _ := pNotifyIcon.Call(op, uintptr(unsafe.Pointer(data)))
	return ok != 0
}

func (a *app) tryAddTray() {
	if a.hasTray {
		return
	}
	a.trayAttempts++
	d := a.iconData()
	d.Flags = nifMessage | nifIcon | nifTip | nifShowTip
	d.Callback = wmTrayEvent
	d.Icon = a.icon
	copy(d.Tip[:], windows.StringToUTF16("EyeBreak · 护眼提醒"))
	if notifyIcon(nimAdd, &d) {
		a.hasTray = true
		d.TimeoutOrVersion = 4 // NOTIFYICON_VERSION_4
		a.trayVersion4 = notifyIcon(nimSetVersion, &d)
		pKillTimer.Call(a.tray, wakeTrayRetry)
		if a.panel != nil && a.panel.feedback == noTrayMessage {
			a.panel.say(a.panelHint())
		}
	} else if a.trayAttempts == 1 {
		pSetTimer.Call(a.tray, wakeTrayRetry, 2000, 0)
	} else if a.trayAttempts >= 30 {
		pKillTimer.Call(a.tray, wakeTrayRetry)
	}
}

func (a *app) deleteTray() {
	if a.hasTray {
		d := a.iconData()
		notifyIcon(nimDelete, &d)
	}
}

func (a *app) showReminder() {
	if !a.available() || !a.hasTray {
		return
	}
	var shellState uint32
	hr, _, _ := pNotificationState.Call(uintptr(unsafe.Pointer(&shellState)))
	const acceptsNotifications = 5
	if int32(hr) >= 0 && shellState != acceptsNotifications {
		return
	}
	d := reminderNotice(a.iconData(), a.cfg.BreakSeconds)
	notifyIcon(nimModify, &d)
}

func reminderNotice(d notifyIconData, seconds int) notifyIconData {
	d.Flags = nifInfo | nifRealtime // Drop it rather than queue it for later.
	d.InfoFlags = niifInfo | niifNoSound | niifRespectQuietTime
	copy(d.InfoTitle[:], windows.StringToUTF16("让眼睛休息一下"))
	copy(d.Info[:], windows.StringToUTF16(fmt.Sprintf("望向远处 %d 秒，放松一下眼睛。", seconds)))
	return d
}

func (a *app) trayEvent(lparam uintptr) {
	event := low(lparam)
	if a.trayVersion4 {
		switch event {
		case ninSelect, ninKeySelect:
			if err := a.openPanel(); err != nil {
				showError(err)
			}
		case wmContextMenu:
			a.openTrayMenu(a.trayAnchor())
		}
		return
	}
	// Legacy callback shape, used if Explorer could not set version 4.
	switch event {
	case wmLButtonUp:
		if err := a.openPanel(); err != nil {
			showError(err)
		}
	case wmRButtonUp:
		a.openTrayMenu(a.trayAnchor())
	}
}

func (a *app) trayAnchor() point {
	type iconIdentifier struct {
		Size uint32
		Hwnd uintptr
		ID   uint32
		GUID windows.GUID
	}
	d := iconIdentifier{Size: uint32(unsafe.Sizeof(iconIdentifier{})), Hwnd: a.tray, ID: 1}
	var bounds rect
	hr, _, _ := pNotifyIconRect.Call(uintptr(unsafe.Pointer(&d)), uintptr(unsafe.Pointer(&bounds)))
	if int32(hr) >= 0 && bounds.Right > bounds.Left {
		return point{X: bounds.Left, Y: bounds.Bottom}
	}
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt
}

func (a *app) openTrayMenu(pt point) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	item := func(id uintptr, title string, enabled bool) {
		const mfGrayed = 1
		flags := uintptr(0)
		if !enabled {
			flags = mfGrayed
		}
		pAppendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(wide(title))))
	}
	item(menuShow, "打开 EyeBreak", true)
	item(menuSnooze, "稍后 5 分钟", a.schedule.Available() && !a.schedule.Paused())
	pauseLabel := "暂停提醒"
	if a.schedule.Paused() {
		pauseLabel = "继续提醒"
	}
	item(menuPause, pauseLabel, true)
	pAppendMenu.Call(menu, 0x0800, 0, 0) // MF_SEPARATOR
	item(menuExit, "退出", true)

	// Set foreground only in response to an explicit tray click; the shell
	// needs this pairing so an outside click dismisses the context menu.
	pSetForegroundWindow.Call(a.tray)
	const trackOptions = 0x0100 | 0x0080 | 0x0002 // RETURNCMD | NONOTIFY | RIGHTBUTTON
	id, _, _ := pTrackPopupMenu.Call(menu, trackOptions, ip(pt.X), ip(pt.Y), a.tray, 0)
	pPostMessage.Call(a.tray, wmNull, 0, 0)
	switch id {
	case menuShow:
		if err := a.openPanel(); err != nil {
			showError(err)
		}
	case menuSnooze:
		a.snooze()
	case menuPause:
		a.togglePause()
	case menuExit:
		pPostQuitMessage.Call(0)
	default:
		d := a.iconData()
		notifyIcon(nimSetFocus, &d)
	}
}

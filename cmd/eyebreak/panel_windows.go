package main

import (
	"fmt"
	"strconv"
	"time"
	"unsafe"

	"github.com/ssxyyds/EyeBreak/internal/reminder"
	"github.com/ssxyyds/EyeBreak/internal/settings"
	"github.com/ssxyyds/EyeBreak/internal/startup"
)

const (
	panelWidth       = 352
	panelHeight      = 304
	panelStyle       = wsCaption | wsSysMenu | wsClipChildren
	panelExStyle     = wsExControlParent
	refreshCountdown = 1
	noTrayMessage    = "托盘暂不可用，关闭将退出。"

	ssCenterImage = 0x0200
	esNumber      = 0x2000
	esCenter      = 0x0001
	bsAutoCheck   = 0x0003
	bsRightButton = 0x0020
)

const (
	idPause = 100 + iota
	idHeadline
	idCountdown
	idIntervalLabel
	idInterval
	idMinutes
	idBreakLabel
	idBreak
	idSeconds
	idStartup
	idFeedback
)

type control struct {
	id          uintptr
	class, text string
	style       uint32
	x, y, w, h  int32
	font        int
}

// Static labels immediately precede their edits in tab order. The button,
// checkbox and edits keep their native input and accessibility semantics.
var layout = []control{
	{idHeadline, "STATIC", "", ssCenterImage, 24, 19, 196, 22, 0},
	{idCountdown, "STATIC", "", ssCenterImage, 21, 42, 214, 67, 2},
	{idPause, "BUTTON", "", wsTabStop, 240, 58, 88, 34, 0},
	{idIntervalLabel, "STATIC", "提醒间隔", ssCenterImage, 24, 141, 194, 36, 0},
	{idInterval, "EDIT", "", wsTabStop | esNumber | esCenter, 245, 150, 42, 20, 0},
	{idMinutes, "STATIC", "分钟", ssCenterImage, 300, 141, 28, 36, 1},
	{idBreakLabel, "STATIC", "休息时长", ssCenterImage, 24, 186, 194, 36, 0},
	{idBreak, "EDIT", "", wsTabStop | esNumber | esCenter, 245, 195, 42, 20, 0},
	{idSeconds, "STATIC", "秒", ssCenterImage, 300, 186, 28, 36, 1},
	{idStartup, "BUTTON", "登录时启动", wsTabStop | bsAutoCheck | bsRightButton, 24, 231, 304, 34, 0},
	{idFeedback, "STATIC", "", ssCenterImage, 24, 273, 304, 20, 1},
}

type panel struct {
	hwnd                              uintptr
	dpi                               int32
	controls                          map[uintptr]uintptr
	fonts                             [3]uintptr
	ticking, closing                  bool
	startupRegistered, startupUnknown bool
	countdown, headline, pauseLabel   string
	feedback                          string
	progress                          int32
	appearance                        panelAppearance
}

func (a *app) openPanel() error {
	if a.panel == nil {
		if err := a.createPanel(); err != nil {
			return err
		}
		// The first ShowWindow call could inherit a hidden sign-in launch's
		// STARTUPINFO. This request is explicit, so show the existing size.
		const flags = swpNoMove | swpNoSize | swpNoZOrder | swpNoActivate | swpShowWindow
		if ok, _, err := pSetWindowPos.Call(a.panel.hwnd, 0, 0, 0, 0, 0, flags); ok == 0 {
			pDestroyWindow.Call(a.panel.hwnd)
			return winError("show EyeBreak window", err)
		}
	} else if iconic, _, _ := pIsIconic.Call(a.panel.hwnd); iconic != 0 {
		pShowWindow.Call(a.panel.hwnd, swRestore)
	}
	pSetForegroundWindow.Call(a.panel.hwnd)
	return nil
}

func (a *app) createPanel() error {
	const useDefault int32 = -2147483648 // CW_USEDEFAULT
	dpi, _, _ := pSystemDPI.Call()
	if dpi == 0 {
		dpi = 96
	}
	w, h := panelSize(int32(dpi))
	hwnd, err := createWindow(panelExStyle, panelStyle, panelClass, "EyeBreak", useDefault, useDefault, w, h, 0, 0, a.instance)
	if err != nil {
		return err
	}
	p := &panel{hwnd: hwnd, dpi: int32(inheritDPI(hwnd)), controls: make(map[uintptr]uintptr, len(layout))}
	a.panel = p
	p.readColors()
	for _, c := range layout {
		child, err := createWindow(0, wsChild|wsVisible|c.style, c.class, c.text,
			p.scale(c.x), p.scale(c.y), p.scale(c.w), p.scale(c.h), hwnd, c.id, a.instance)
		if err != nil {
			pDestroyWindow.Call(hwnd)
			return err
		}
		p.controls[c.id] = child
	}
	p.setupScale()
	actualW, actualH := panelSize(p.dpi)
	pSetWindowPos.Call(hwnd, 0, 0, 0, ip(actualW), ip(actualH), swpNoMove|swpNoZOrder|swpNoActivate)
	for _, id := range []uintptr{idInterval, idBreak} {
		pSendMessage.Call(p.controls[id], 0x00c5, 3, 0) // EM_LIMITTEXT
	}
	p.setValues(a.cfg)
	registered, regErr := startup.Registered(a.executable)
	p.startupRegistered, p.startupUnknown = registered, regErr != nil
	p.checkStartup(registered)
	setEnabled(p.controls[idStartup], !p.startupUnknown)
	p.say(a.panelHint())
	a.updatePanel(time.Now())
	return nil
}

func panelSize(dpi int32) (int32, int32) {
	r := rect{Right: mulDPI(panelWidth, dpi), Bottom: mulDPI(panelHeight, dpi)}
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&r)), panelStyle, 0, panelExStyle, uintptr(dpi))
	return r.Right - r.Left, r.Bottom - r.Top
}

func mulDPI(v, dpi int32) int32      { return (v*dpi + 48) / 96 }
func (p *panel) scale(v int32) int32 { return mulDPI(v, p.dpi) }

func nativeFont(size, weight, dpi int32) uintptr {
	h, _, _ := pCreateFont.Call(ip(-(size*dpi+36)/72), 0, 0, 0, ip(weight), 0, 0, 0,
		1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	return h
}

func (p *panel) setupScale() {
	previous := p.fonts
	p.fonts = [3]uintptr{nativeFont(10, 400, p.dpi), nativeFont(9, 400, p.dpi), nativeFont(42, 400, p.dpi)}
	for _, c := range layout {
		hwnd := p.controls[c.id]
		pSetWindowPos.Call(hwnd, 0, ip(p.scale(c.x)), ip(p.scale(c.y)), ip(p.scale(c.w)), ip(p.scale(c.h)), swpNoActivate|swpNoZOrder)
		pSendMessage.Call(hwnd, wmSetFont, p.fonts[c.font], 1)
	}
	for _, font := range previous {
		discardGDI(font)
	}
	pInvalidateRect.Call(p.hwnd, 0, 1)
}

func (a *app) panelHint() string {
	switch {
	case !a.hasTray:
		return noTrayMessage
	case a.configWarning:
		return "设置读取失败，已使用默认值。"
	case a.panel.startupUnknown:
		return "无法读取登录启动状态。"
	default:
		return "关闭窗口后仍在托盘运行"
	}
}

func (p *panel) say(text string) { updateLabel(p.controls[idFeedback], &p.feedback, text) }

func updateLabel(hwnd uintptr, previous *string, text string) {
	if *previous != text {
		setText(hwnd, text)
		*previous = text
	}
}

func (p *panel) setValues(cfg settings.Config) {
	values := [2]int{cfg.IntervalMinutes, cfg.BreakSeconds}
	for i, id := range [2]uintptr{idInterval, idBreak} {
		hwnd, text := p.controls[id], strconv.Itoa(values[i])
		if getText(hwnd) != text {
			setText(hwnd, text)
		}
	}
}

func (p *panel) checkStartup(check bool) {
	value := uintptr(0)
	if check {
		value = 1
	}
	pSendMessage.Call(p.controls[idStartup], 0x00f1, value, 0) // BM_SETCHECK
}

func (a *app) updatePanel(now time.Time) {
	p := a.panel
	if p == nil || p.closing {
		return
	}
	running := a.schedule.Available() && !a.schedule.Paused()
	if running != p.ticking {
		if running {
			ret, _, _ := pSetTimer.Call(p.hwnd, refreshCountdown, 1000, 0)
			p.ticking = ret != 0
		} else {
			pKillTimer.Call(p.hwnd, refreshCountdown)
			p.ticking = false
		}
	}
	headline, pauseLabel := "下次提醒", "暂停提醒"
	switch {
	case a.schedule.Paused():
		headline, pauseLabel = "提醒已暂停", "继续提醒"
	case !a.schedule.Available():
		headline = "等待恢复"
	case a.schedule.Snoozed():
		headline = "提醒已暂缓"
	}
	remaining := a.schedule.Remaining(now)
	countdown := "—"
	if a.schedule.Available() || a.schedule.Paused() {
		countdown = formatRemaining(remaining)
	}
	period := a.interval()
	if a.schedule.Snoozed() {
		period = reminder.SnoozeDuration
	}
	track := p.box(timerTrack)
	fill := progressWidth(remaining, period, track.Right-track.Left)
	if fill != p.progress || headline != p.headline {
		p.progress = fill
		pInvalidateRect.Call(p.hwnd, uintptr(unsafe.Pointer(&track)), 0)
	}
	updateLabel(p.controls[idCountdown], &p.countdown, countdown)
	updateLabel(p.controls[idHeadline], &p.headline, headline)
	updateLabel(p.controls[idPause], &p.pauseLabel, pauseLabel)
}

func formatRemaining(remaining time.Duration) string {
	total := int((max(0, remaining) + time.Second - 1) / time.Second)
	if total >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", total/3600, total/60%60, total%60)
	}
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

func progressWidth(remaining, interval time.Duration, width int32) int32 {
	if interval <= 0 || remaining <= 0 {
		return 0
	}
	return int32((min(remaining, interval)*time.Duration(width) + interval/2) / interval)
}

// Called at the end of an edit, never while typing. Restore the last effective
// values on failure so the window never displays a schedule it couldn't save.
func (a *app) commitPanel() bool {
	p := a.panel
	interval, _ := strconv.Atoi(getText(p.controls[idInterval]))
	duration, _ := strconv.Atoi(getText(p.controls[idBreak]))
	cfg := settings.Config{IntervalMinutes: interval, BreakSeconds: duration}
	if err := cfg.Validate(); err != nil {
		p.setValues(a.cfg)
		p.say(err.Error())
		return false
	}
	if cfg == a.cfg {
		p.setValues(cfg)
		return true
	}
	if err := settings.Save(a.configPath, cfg); err != nil {
		p.setValues(a.cfg)
		p.say("无法保存设置，已恢复上次的数值。")
		return false
	}
	intervalChanged := cfg.IntervalMinutes != a.cfg.IntervalMinutes
	a.cfg, a.configWarning = cfg, false
	p.setValues(cfg)
	p.say(a.panelHint())
	if intervalChanged {
		a.schedule.SetInterval(time.Now(), a.interval())
		a.applySchedule()
	}
	return true
}

func (a *app) changeStartup() {
	p := a.panel
	if p.startupUnknown {
		return
	}
	checked, _, _ := pSendMessage.Call(p.controls[idStartup], 0x00f0, 0, 0) // BM_GETCHECK
	enabled := checked == 1
	if enabled == p.startupRegistered {
		return
	}
	if err := startup.Set(a.executable, enabled); err != nil {
		p.checkStartup(p.startupRegistered)
		p.say("无法更改登录启动，已恢复原设置。")
		return
	}
	p.startupRegistered = enabled
	p.say(a.panelHint())
}

func (a *app) handlePanelMessage(m *msg) bool {
	p := a.panel
	if p == nil {
		return false
	}
	// Enter commits an edit without making Pause the default action.
	if m.Message == 0x0100 && m.WParam == 0x0d && // WM_KEYDOWN / VK_RETURN
		(m.Hwnd == p.controls[idInterval] || m.Hwnd == p.controls[idBreak]) {
		a.commitPanel()
		return true
	}
	handled, _, _ := pIsDialogMessage.Call(p.hwnd, uintptr(unsafe.Pointer(m)))
	return handled != 0
}

func panelWindowProc(hwnd, message, wparam, lparam uintptr) uintptr {
	if a := active; a != nil && a.panel != nil && a.panel.hwnd == hwnd {
		p := a.panel
		switch message {
		case wmCommand:
			id, code := uintptr(low(wparam)), high(wparam)
			switch {
			case p.closing:
			case id == 2 && code == 0: // IDCANCEL (Escape)
				pPostMessage.Call(hwnd, wmClose, 0, 0)
			case id == idPause && code == 0:
				a.togglePause()
			case id == idStartup && code == 0:
				a.changeStartup()
			case id == idInterval || id == idBreak:
				switch code {
				case 0x0100: // EN_SETFOCUS
					p.invalidateField(id)
				case 0x0200: // EN_KILLFOCUS
					a.commitPanel()
					p.invalidateField(id)
				case 0x0300: // EN_CHANGE: clear stale feedback without persisting yet.
					p.say(a.panelHint())
				}
			}
			return 0
		case wmLButtonDown:
			// Clicking the canvas ends an edit just like tabbing out of it.
			pSetFocus.Call(hwnd)
			return 0
		case wmClose:
			if !a.commitPanel() {
				return 0
			}
			if a.hasTray {
				pDestroyWindow.Call(hwnd)
			} else {
				pPostQuitMessage.Call(0)
			}
			return 0
		case wmDestroy:
			p.closing = true
			pKillTimer.Call(hwnd, refreshCountdown)
			// The child controls are destroyed after WM_DESTROY.
			for _, child := range p.controls {
				pSendMessage.Call(child, wmSetFont, 0, 0)
			}
			for _, font := range p.fonts {
				discardGDI(font)
			}
			p.appearance.release()
			a.panel = nil
			return 0
		case wmTimer:
			if wparam == refreshCountdown {
				a.updatePanel(time.Now())
			}
			return 0
		case wmDPIChanged:
			p.dpi = int32(low(wparam))
			if p.dpi == 0 {
				p.dpi = 96
			}
			var position rect
			w, h := panelSize(p.dpi)
			flags := uintptr(swpNoActivate | swpNoZOrder)
			if lparam != 0 && pCopyMemory.Find() == nil {
				pCopyMemory.Call(uintptr(unsafe.Pointer(&position)), lparam, unsafe.Sizeof(position))
			} else {
				flags |= swpNoMove
			}
			pSetWindowPos.Call(hwnd, 0, ip(position.Left), ip(position.Top), ip(w), ip(h), flags)
			p.setupScale()
			a.updatePanel(time.Now())
			return 0
		case wmPaint:
			p.paint()
			return 0
		case wmEraseBackground:
			p.erase(wparam)
			return 1
		case wmNotify:
			return p.customDraw(lparam)
		case wmCtlColorStatic, wmCtlColorEdit:
			return p.colorText(wparam, lparam)
		case wmSysColorChange, wmSettingChange, wmThemeChanged:
			p.readColors()
			// Include the controls when changing contrast/theme, not just the parent.
			pRedrawWindow.Call(hwnd, 0, 0, 0x0001|0x0004|0x0080) // INVALIDATE | ERASE | ALLCHILDREN
		}
	}
	ret, _, _ := pDefWindowProc.Call(hwnd, message, wparam, lparam)
	return ret
}

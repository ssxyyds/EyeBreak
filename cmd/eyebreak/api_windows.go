package main

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	wtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")

	pRegisterClass            = user32.NewProc("RegisterClassExW")
	pCreateWindow             = user32.NewProc("CreateWindowExW")
	pDefWindowProc            = user32.NewProc("DefWindowProcW")
	pDestroyWindow            = user32.NewProc("DestroyWindow")
	pFindWindow               = user32.NewProc("FindWindowW")
	pGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	pAllowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
	pGetMessage               = user32.NewProc("GetMessageW")
	pTranslateMessage         = user32.NewProc("TranslateMessage")
	pDispatchMessage          = user32.NewProc("DispatchMessageW")
	pIsDialogMessage          = user32.NewProc("IsDialogMessageW")
	pPostMessage              = user32.NewProc("PostMessageW")
	pPostQuitMessage          = user32.NewProc("PostQuitMessage")
	pSendMessage              = user32.NewProc("SendMessageW")
	pRegisterWindowMessage    = user32.NewProc("RegisterWindowMessageW")
	pShowWindow               = user32.NewProc("ShowWindow")
	pIsIconic                 = user32.NewProc("IsIconic")
	pSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	pSetFocus                 = user32.NewProc("SetFocus")
	pSetWindowPos             = user32.NewProc("SetWindowPos")
	pEnableWindow             = user32.NewProc("EnableWindow")
	pSetWindowText            = user32.NewProc("SetWindowTextW")
	pGetWindowText            = user32.NewProc("GetWindowTextW")
	pGetSysColor              = user32.NewProc("GetSysColor")
	pGetSysColorBrush         = user32.NewProc("GetSysColorBrush")
	pSystemParametersInfo     = user32.NewProc("SystemParametersInfoW")
	pInvalidateRect           = user32.NewProc("InvalidateRect")
	pSetTimer                 = user32.NewProc("SetTimer")
	pKillTimer                = user32.NewProc("KillTimer")
	pSystemDPI                = user32.NewProc("GetDpiForSystem")
	pWindowDPI                = user32.NewProc("GetDpiForWindow")
	pAdjustWindowRect         = user32.NewProc("AdjustWindowRectExForDpi")
	pLoadIcon                 = user32.NewProc("LoadIconW")
	pLoadCursor               = user32.NewProc("LoadCursorW")
	pMessageBox               = user32.NewProc("MessageBoxW")
	pGetCursorPos             = user32.NewProc("GetCursorPos")
	pCreatePopupMenu          = user32.NewProc("CreatePopupMenu")
	pAppendMenu               = user32.NewProc("AppendMenuW")
	pTrackPopupMenu           = user32.NewProc("TrackPopupMenuEx")
	pDestroyMenu              = user32.NewProc("DestroyMenu")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pCopyMemory      = kernel32.NewProc("RtlMoveMemory")
	pCreateFont      = gdi32.NewProc("CreateFontW")
	pDeleteObject    = gdi32.NewProc("DeleteObject")
	pSetTextColor    = gdi32.NewProc("SetTextColor")
	pSetBkColor      = gdi32.NewProc("SetBkColor")

	pNotifyIcon        = shell32.NewProc("Shell_NotifyIconW")
	pNotifyIconRect    = shell32.NewProc("Shell_NotifyIconGetRect")
	pNotificationState = shell32.NewProc("SHQueryUserNotificationState")
	pWTSRegister       = wtsapi32.NewProc("WTSRegisterSessionNotification")
	pWTSUnregister     = wtsapi32.NewProc("WTSUnRegisterSessionNotification")
	pWTSQuerySession   = wtsapi32.NewProc("WTSQuerySessionInformationW")
	pWTSFreeMemory     = wtsapi32.NewProc("WTSFreeMemory")
)

const (
	wmNull             = 0x0000
	wmDestroy          = 0x0002
	wmClose            = 0x0010
	wmQueryEndSession  = 0x0011
	wmSysColorChange   = 0x0015
	wmEndSession       = 0x0016
	wmTimeChange       = 0x001e
	wmSettingChange    = 0x001a
	wmSetFont          = 0x0030
	wmContextMenu      = 0x007b
	wmCommand          = 0x0111
	wmTimer            = 0x0113
	wmCtlColorStatic   = 0x0138
	wmLButtonDown      = 0x0201
	wmLButtonUp        = 0x0202
	wmRButtonUp        = 0x0205
	wmPowerBroadcast   = 0x0218
	wmWTSSessionChange = 0x02b1
	wmDPIChanged       = 0x02e0
	wmApp              = 0x8000
	wmTrayEvent        = wmApp + 1
	wmShowPanel        = wmApp + 2

	wsPopup        = 0x80000000
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsClipChildren = 0x02000000
	wsCaption      = 0x00c00000
	wsSysMenu      = 0x00080000
	wsTabStop      = 0x00010000

	wsExControlParent = 0x00010000

	swRestore     = 9
	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010
	swpShowWindow = 0x0040

	colorWindow     = 5
	colorWindowText = 8
	colorGrayText   = 17
)

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}

func wide(s string) *uint16 {
	v, err := windows.UTF16PtrFromString(s)
	if err != nil {
		panic(err)
	} // All callers use controlled text, never a raw command line.
	return v
}

func ip(v int32) uintptr    { return uintptr(v) }
func low(v uintptr) uint16  { return uint16(v) }
func high(v uintptr) uint16 { return uint16(v >> 16) }

func winError(action string, err error) error {
	if err == nil || errors.Is(err, windows.ERROR_SUCCESS) {
		return errors.New(action)
	}
	return fmt.Errorf("%s: %w", action, err)
}

func windowClass(instance, icon uintptr, name string, callback uintptr, background uintptr) error {
	cursor, _, _ := pLoadCursor.Call(0, 32512) // IDC_ARROW
	wc := wndClass{
		Size: uint32(unsafe.Sizeof(wndClass{})), Proc: callback, Instance: instance,
		Icon: icon, SmallIcon: icon, Cursor: cursor, Background: background, ClassName: wide(name),
	}
	ret, _, err := pRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))
	if ret == 0 {
		return winError("RegisterClassExW", err)
	}
	return nil
}

func createWindow(ex, style uint32, class, title string, x, y, w, h int32, parent, id, instance uintptr) (uintptr, error) {
	hwnd, _, err := pCreateWindow.Call(uintptr(ex), uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(title))),
		uintptr(style), ip(x), ip(y), ip(w), ip(h), parent, id, instance, 0)
	if hwnd == 0 {
		return 0, winError("CreateWindowExW: "+class, err)
	}
	return hwnd, nil
}

func setText(hwnd uintptr, text string) {
	pSetWindowText.Call(hwnd, uintptr(unsafe.Pointer(wide(text))))
}

func showError(err error) {
	pMessageBox.Call(0, uintptr(unsafe.Pointer(wide("EyeBreak 无法启动。\n\n"+err.Error()))),
		uintptr(unsafe.Pointer(wide("EyeBreak"))), 0x10)
}

func getText(hwnd uintptr) string {
	var buf [32]uint16
	pGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf[:])
}

func setEnabled(hwnd uintptr, enabled bool) {
	v := uintptr(0)
	if enabled {
		v = 1
	}
	pEnableWindow.Call(hwnd, v)
}

func inheritDPI(hwnd uintptr) uintptr {
	dpi, _, _ := pWindowDPI.Call(hwnd)
	if dpi == 0 {
		return 96
	}
	return dpi
}

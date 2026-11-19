package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	pBeginPaint      = user32.NewProc("BeginPaint")
	pEndPaint        = user32.NewProc("EndPaint")
	pFillRect        = user32.NewProc("FillRect")
	pDrawText        = user32.NewProc("DrawTextW")
	pGetClientRect   = user32.NewProc("GetClientRect")
	pGetFocus        = user32.NewProc("GetFocus")
	pRedrawWindow    = user32.NewProc("RedrawWindow")
	pSolidBrush      = gdi32.NewProc("CreateSolidBrush")
	pGetStockObject  = gdi32.NewProc("GetStockObject")
	pSelectObject    = gdi32.NewProc("SelectObject")
	pSetDCBrushColor = gdi32.NewProc("SetDCBrushColor")
	pSetDCPenColor   = gdi32.NewProc("SetDCPenColor")
	pSetBkMode       = gdi32.NewProc("SetBkMode")
	pRoundRect       = gdi32.NewProc("RoundRect")
	pDwmWindowAttr   = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

const (
	wmPaint           = 0x000f
	wmEraseBackground = 0x0014
	wmNotify          = 0x004e
	wmCtlColorEdit    = 0x0133
	wmThemeChanged    = 0x031a
)

var timerTrack = rect{24, 118, 328, 122}

type palette struct {
	canvas, field, ink, muted, accent, stroke, track, tint, hover, pressed uintptr
}

func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }

var lightPalette = palette{
	canvas: rgb(249, 251, 250), field: rgb(255, 255, 255),
	ink: rgb(24, 46, 41), muted: rgb(77, 96, 90), accent: rgb(40, 113, 96),
	stroke: rgb(191, 206, 200), track: rgb(221, 233, 228), tint: rgb(234, 243, 239),
	hover: rgb(222, 237, 230), pressed: rgb(208, 228, 219),
}

type panelAppearance struct {
	colors                  palette
	canvasBrush, fieldBrush uintptr
	standard                bool
}

func discardGDI(object uintptr) {
	if object != 0 {
		pDeleteObject.Call(object)
	}
}

func (a *panelAppearance) release() {
	discardGDI(a.canvasBrush)
	discardGDI(a.fieldBrush)
}

func (p *panel) readColors() {
	type highContrast struct {
		Size, Flags uint32
		Scheme      *uint16
	}
	hc := highContrast{Size: uint32(unsafe.Sizeof(highContrast{}))}
	pSystemParametersInfo.Call(0x42, uintptr(hc.Size), uintptr(unsafe.Pointer(&hc)), 0) // SPI_GETHIGHCONTRAST
	sysColor := func(idx uintptr) uintptr { c, _, _ := pGetSysColor.Call(idx); return c }
	canvas := sysColor(colorWindow)
	standard := hc.Flags&1 != 0 || canvas&0xff < 224 || (canvas>>8)&0xff < 224 || (canvas>>16)&0xff < 224
	colors := lightPalette
	if standard {
		ink := sysColor(colorWindowText)
		colors = palette{canvas: canvas, field: canvas, ink: ink, muted: ink,
			accent: sysColor(13), stroke: ink, track: sysColor(colorGrayText)} // COLOR_HIGHLIGHT
	}
	if p.appearance.canvasBrush != 0 && p.appearance.standard == standard && p.appearance.colors == colors {
		return
	}
	p.appearance.release()
	bg, _, _ := pSolidBrush.Call(colors.canvas)
	field, _, _ := pSolidBrush.Call(colors.field)
	p.appearance = panelAppearance{colors: colors, canvasBrush: bg, fieldBrush: field, standard: standard}

	// Windows 11 supports matching the caption to the client surface. Keep the
	// system caption when using system/high-contrast colors or on Windows 10.
	caption, text := uint32(colors.canvas), uint32(colors.ink)
	if standard {
		caption, text = 0xffffffff, 0xffffffff // DWMWA_COLOR_DEFAULT
	}
	pDwmWindowAttr.Call(p.hwnd, 35, uintptr(unsafe.Pointer(&caption)), unsafe.Sizeof(caption)) // CAPTION_COLOR
	pDwmWindowAttr.Call(p.hwnd, 36, uintptr(unsafe.Pointer(&text)), unsafe.Sizeof(text))       // TEXT_COLOR
}

func (p *panel) box(r rect) rect {
	return rect{p.scale(r.Left), p.scale(r.Top), p.scale(r.Right), p.scale(r.Bottom)}
}

func fieldBox(id uintptr) rect {
	y := int32(145)
	if id == idBreak {
		y += 45
	}
	return rect{240, y, 292, y + 30}
}

func (p *panel) invalidateField(id uintptr) {
	r := p.box(fieldBox(id))
	pInvalidateRect.Call(p.hwnd, uintptr(unsafe.Pointer(&r)), 1)
}

func (a *panelAppearance) brush(field bool) uintptr {
	brush := a.canvasBrush
	if field {
		brush = a.fieldBrush
	}
	if brush == 0 {
		brush, _, _ = pGetSysColorBrush.Call(colorWindow)
	}
	return brush
}

func (p *panel) erase(dc uintptr) {
	var r rect
	pGetClientRect.Call(p.hwnd, uintptr(unsafe.Pointer(&r)))
	paintFill(dc, r, p.appearance.brush(false))
}

func paintFill(dc uintptr, r rect, brush uintptr) {
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
}

func roundBox(dc uintptr, r rect, fill, edge uintptr, diameter int32) {
	if r.Right <= r.Left || r.Bottom <= r.Top {
		return
	}
	brush, _, _ := pGetStockObject.Call(18) // DC_BRUSH
	pen, _, _ := pGetStockObject.Call(19)   // DC_PEN
	oldBrush, _, _ := pSelectObject.Call(dc, brush)
	oldPen, _, _ := pSelectObject.Call(dc, pen)
	pSetDCBrushColor.Call(dc, fill)
	pSetDCPenColor.Call(dc, edge)
	pRoundRect.Call(dc, ip(r.Left), ip(r.Top), ip(r.Right), ip(r.Bottom), ip(diameter), ip(diameter))
	pSelectObject.Call(dc, oldPen)
	pSelectObject.Call(dc, oldBrush)
}

type paintStruct struct {
	DC                 uintptr
	Erase              int32
	Paint              rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}

func (p *panel) paint() {
	var ps paintStruct
	dc, _, _ := pBeginPaint.Call(p.hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	colors := p.appearance.colors
	r := p.box(timerTrack)
	diameter := r.Bottom - r.Top
	roundBox(dc, r, colors.track, colors.track, diameter)
	r.Right = r.Left + p.progress
	roundBox(dc, r, colors.accent, colors.accent, min(diameter, p.progress))

	focus, _, _ := pGetFocus.Call()
	for _, id := range [...]uintptr{idInterval, idBreak} {
		edge := colors.stroke
		if focus == p.controls[id] {
			edge = colors.accent
		}
		roundBox(dc, p.box(fieldBox(id)), colors.field, edge, p.scale(12))
	}
	pEndPaint.Call(p.hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (p *panel) colorText(dc, control uintptr) uintptr {
	colors := p.appearance.colors
	text, bg := colors.ink, colors.canvas
	field := false
	switch control {
	case p.controls[idHeadline], p.controls[idMinutes], p.controls[idSeconds], p.controls[idFeedback]:
		text = colors.muted
	case p.controls[idInterval], p.controls[idBreak]:
		bg, field = colors.field, true
	}
	pSetTextColor.Call(dc, text)
	pSetBkColor.Call(dc, bg)
	return p.appearance.brush(field)
}

type notifyHeader struct {
	From, ID uintptr
	Code     int32
}

type customDraw struct {
	Header notifyHeader
	Stage  uint32
	DC     uintptr
	Box    rect
	Item   uintptr
	State  uint32
	Param  uintptr
}

func (p *panel) customDraw(lparam uintptr) uintptr {
	if lparam == 0 || p.appearance.standard {
		return 0 // CDRF_DODEFAULT
	}
	var hdr notifyHeader
	pCopyMemory.Call(uintptr(unsafe.Pointer(&hdr)), lparam, unsafe.Sizeof(hdr))
	if hdr.Code != -12 || (hdr.ID != idPause && hdr.ID != idStartup) { // NM_CUSTOMDRAW
		return 0
	}
	var d customDraw
	pCopyMemory.Call(uintptr(unsafe.Pointer(&d)), lparam, unsafe.Sizeof(d))
	if d.Stage != 1 { // CDDS_PREPAINT
		return 0
	}
	p.paintButton(d)
	return 0x0004 // CDRF_SKIPDEFAULT
}

func (p *panel) paintButton(d customDraw) {
	const (
		selected = 0x0001
		disabled = 0x0004
		focused  = 0x0010
		hot      = 0x0040
		center   = 0x0001
	)
	colors := p.appearance.colors
	paintFill(d.DC, d.Box, p.appearance.brush(false))
	ink, alignment := colors.ink, uintptr(center)
	text := getText(d.Header.From)
	if d.Header.ID == idPause {
		fill := colors.tint
		switch {
		case d.State&selected != 0:
			fill = colors.pressed
		case d.State&hot != 0:
			fill = colors.hover
		}
		edge := fill
		if d.State&focused != 0 {
			edge = colors.accent
		}
		roundBox(d.DC, d.Box, fill, edge, p.scale(16))
	} else {
		alignment = 0
		r := d.Box
		r.Right -= p.scale(3)
		r.Left = r.Right - p.scale(36)
		r.Top += (r.Bottom - r.Top - p.scale(20)) / 2
		r.Bottom = r.Top + p.scale(20)
		fill, edge, thumb := colors.track, colors.stroke, colors.muted
		checked, _, _ := pSendMessage.Call(d.Header.From, 0x00f0, 0, 0) // BM_GETCHECK
		if checked == 1 {
			fill, edge, thumb = colors.accent, colors.accent, colors.field
		} else if d.State&hot != 0 {
			fill = colors.hover
		}
		if d.State&focused != 0 {
			gap := p.scale(3)
			outline := rect{r.Left - gap, r.Top - gap, r.Right + gap, r.Bottom + gap}
			roundBox(d.DC, outline, colors.canvas, colors.accent, p.scale(26))
		}
		if d.State&disabled != 0 {
			ink, thumb = colors.muted, colors.stroke
		}
		roundBox(d.DC, r, fill, edge, p.scale(20))
		knob := rect{Left: r.Left + p.scale(3), Top: r.Top + p.scale(3)}
		if checked == 1 {
			knob.Left = r.Right - p.scale(17)
		}
		knob.Right, knob.Bottom = knob.Left+p.scale(14), knob.Top+p.scale(14)
		roundBox(d.DC, knob, thumb, thumb, p.scale(14))
	}
	oldFont, _, _ := pSelectObject.Call(d.DC, p.fonts[0])
	oldColor, _, _ := pSetTextColor.Call(d.DC, ink)
	oldMode, _, _ := pSetBkMode.Call(d.DC, 1) // TRANSPARENT
	const flags = 0x0004 | 0x0020 | 0x0800    // VCENTER | SINGLELINE | NOPREFIX
	pDrawText.Call(d.DC, uintptr(unsafe.Pointer(wide(text))), ^uintptr(0), uintptr(unsafe.Pointer(&d.Box)), flags|alignment)
	pSetBkMode.Call(d.DC, oldMode)
	pSetTextColor.Call(d.DC, oldColor)
	if oldFont != 0 {
		pSelectObject.Call(d.DC, oldFont)
	}
}

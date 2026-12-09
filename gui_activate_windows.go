//go:build windows

package main

// The activation screens: "Activate Banger Saver" (enter your serial key) and
// "You're activated!". The key box is a real Windows text box (so typing,
// pasting, selecting and the right-click menu all work normally), styled to
// match the matte UI.

import (
	"syscall"
	"unsafe"

	"bangersaver/internal/license"
)

var (
	pSetFocus            = user32DLL.NewProc("SetFocus")
	pGetFocus            = user32DLL.NewProc("GetFocus")
	pSendMessageW        = user32DLL.NewProc("SendMessageW")
	pGetWindowTextW      = user32DLL.NewProc("GetWindowTextW")
	pGetWindowTextLength = user32DLL.NewProc("GetWindowTextLengthW")
	pSetWindowTextW      = user32DLL.NewProc("SetWindowTextW")
	pCreateFontW         = gdi32DLL.NewProc("CreateFontW")
	pCreateSolidBrush    = gdi32DLL.NewProc("CreateSolidBrush")
	pSetTextColor        = gdi32DLL.NewProc("SetTextColor")
	pSetBkColor          = gdi32DLL.NewProc("SetBkColor")
)

const (
	phaseActivate  = 3
	phaseActivated = 4

	wmSetFocus       = 0x0007
	wmSetFont        = 0x0030
	wmCommand        = 0x0111
	wmCtlColorEdit   = 0x0133
	wmPaste          = 0x0302
	emSetSel         = 0x00B1
	emLimitText      = 0x00C5
	emSetCueBanner   = 0x1501
	enSetFocus       = 0x0100
	enKillFocus      = 0x0200
	enChange         = 0x0300
	editID           = 100
	wsClipChildren   = 0x02000000
	keyFieldBg       = 0xFF14171C
	keyFieldBgRef    = 0x001C1714 // COLORREF (0x00BBGGRR) of keyFieldBg
	keyFieldTextRef  = 0x00F0EAE6 // #E6EAF0 chrome
	fieldX, fieldY   = float32(190), float32(262)
	fieldW, fieldH   = float32(500), float32(58)
	editH            = float32(30)
	activateHelpLine = "Need help? venusflydubz.com"
)

// activation state, kept on the app
type activation struct {
	edit      uintptr
	editFont  uintptr
	editBrush uintptr
	editFocus bool
	err       string
	key       string   // activated key body
	pending   []string // files dropped before activating; checked right after
}

func (a *guiApp) createKeyBox(hInst uintptr) {
	cls, _ := syscall.UTF16PtrFromString("EDIT")
	empty, _ := syscall.UTF16PtrFromString("")
	style := uintptr(0x40000000 | 0x00010000 | 0x0001 | 0x0080 | 0x0008) // child, tabstop, centred, auto-scroll, UPPER CASE
	a.act.edit, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(empty)), style,
		0, 0, 10, 10, a.hwnd, editID, hInst, 0)
	if a.act.edit == 0 {
		return
	}
	pSendMessageW.Call(a.act.edit, emLimitText, 48, 0)
	cue, _ := syscall.UTF16PtrFromString("BSVR-XXXX-XXXX-XXXX-XXXX")
	pSendMessageW.Call(a.act.edit, emSetCueBanner, 1, uintptr(unsafe.Pointer(cue)))
	a.act.editBrush, _, _ = pCreateSolidBrush.Call(keyFieldBgRef)
	a.layoutKeyBox()
}

// layoutKeyBox sizes the key box and its font for the current screen scaling.
func (a *guiApp) layoutKeyBox() {
	if a.act.edit == 0 {
		return
	}
	if a.act.editFont != 0 {
		pDeleteObject.Call(a.act.editFont)
	}
	face, _ := syscall.UTF16PtrFromString("Consolas")
	a.act.editFont, _, _ = pCreateFontW.Call(uintptr(int32(-23*a.scale)), 0, 0, 0, 600, 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE_QUALITY*/, 0, uintptr(unsafe.Pointer(face)))
	pSendMessageW.Call(a.act.edit, wmSetFont, a.act.editFont, 1)
	s := a.scale
	x := int32((fieldX + 16) * s)
	y := int32((fieldY + (fieldH-editH)/2 + 1) * s)
	pSetWindowPos.Call(a.act.edit, 0, uintptr(x), uintptr(y), uintptr(int32((fieldW-32)*s)), uintptr(int32(editH*s)), 0x0014)
}

func (a *guiApp) showKeyBox(show bool) {
	if a.act.edit == 0 {
		return
	}
	if show {
		pShowWindow.Call(a.act.edit, 5 /*SW_SHOW*/)
		pSetFocus.Call(a.act.edit)
		pSendMessageW.Call(a.act.edit, emSetSel, 0, ^uintptr(0))
	} else {
		pShowWindow.Call(a.act.edit, 0 /*SW_HIDE*/)
		pSetFocus.Call(a.hwnd)
	}
}

func (a *guiApp) keyBoxText() string {
	n, _, _ := pGetWindowTextLength.Call(a.act.edit)
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(a.act.edit, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

// keyBoxKey handles Enter and Ctrl+A typed in the key box (called from the
// message loop before the box sees them). Returns true if handled.
func (a *guiApp) keyBoxKey(hwnd uintptr, msg uint32, wParam uintptr) bool {
	if a.act.edit == 0 || hwnd != a.act.edit || msg != wmKeyDown {
		return false
	}
	switch wParam {
	case 0x0D: // Enter
		a.action("activate")
		return true
	case 'A':
		if ctrl, _, _ := pGetKeyState.Call(0x11); int16(ctrl) < 0 {
			pSendMessageW.Call(a.act.edit, emSetSel, 0, ^uintptr(0))
			return true
		}
	}
	return false
}

// keyBoxMessage handles the window messages the key box sends its parent.
func (a *guiApp) keyBoxMessage(msg uint32, wParam, lParam uintptr) (uintptr, bool) {
	switch msg {
	case wmCtlColorEdit:
		if lParam == a.act.edit {
			pSetTextColor.Call(wParam, keyFieldTextRef)
			pSetBkColor.Call(wParam, keyFieldBgRef)
			return a.act.editBrush, true
		}
	case wmCommand:
		if wParam&0xFFFF == editID {
			switch wParam >> 16 {
			case enChange:
				if a.act.err != "" {
					a.act.err = ""
					a.invalidate()
				}
			case enSetFocus:
				a.act.editFocus = true
				a.invalidate()
			case enKillFocus:
				a.act.editFocus = false
				a.invalidate()
			}
			return 0, true
		}
	case wmSetFocus:
		if a.phase == phaseActivate && a.act.edit != 0 {
			pSetFocus.Call(a.act.edit)
			return 0, true
		}
	}
	return 0, false
}

func (a *guiApp) activateAction(id string) {
	switch id {
	case "activate":
		text := a.keyBoxText()
		if len(text) == 0 {
			a.act.err = "Type or paste your serial key first."
			pSetFocus.Call(a.act.edit)
			a.invalidate()
			return
		}
		body, err := activateKey(text)
		if err != nil {
			a.act.err = err.Error()
			pSetFocus.Call(a.act.edit)
			pSendMessageW.Call(a.act.edit, emSetSel, 0, ^uintptr(0))
			a.invalidate()
			return
		}
		a.act.key = body
		a.act.err = ""
		a.phase = phaseActivated
		a.hover, a.pressed = "", ""
		a.showKeyBox(false)
		a.invalidate()
	case "paste":
		pSetFocus.Call(a.act.edit)
		pSendMessageW.Call(a.act.edit, emSetSel, 0, ^uintptr(0))
		pSendMessageW.Call(a.act.edit, wmPaste, 0, 0)
	case "field":
		pSetFocus.Call(a.act.edit)
	case "continue":
		a.phase = phaseHome
		a.hover, a.pressed = "", ""
		a.invalidate()
		if p := a.act.pending; len(p) > 0 {
			a.act.pending = nil
			a.start(p)
		}
	}
}

func (a *guiApp) drawActivate(c *canvas) {
	a.header(c)
	c.text("Activate Banger Saver", a.fTitle, colChrome, 0, 104, winW, 38, textOpts{align: alignCenter})
	c.text("Enter the serial key from your purchase email. You only need to do this once on this computer.",
		a.fBody, colBlueGrey, 0, 146, winW, 22, textOpts{align: alignCenter})

	a.panel(c, 150, 190, winW-300, 262)
	c.text(label("Serial key"), a.fSmallB, colSteel, fieldX, 232, 200, 20, textOpts{})

	// The key field (the real text box sits inside it)
	a.addButton("field", fieldX, fieldY, fieldW, fieldH)
	b := solid(keyFieldBg)
	c.fillChamfer(fieldX, fieldY, fieldW, fieldH, 8, b)
	delBrush(b)
	edge := uint32(colSteel)
	switch {
	case a.act.err != "":
		edge = colRed
	case a.act.editFocus:
		edge = colIce
	}
	p := pen(edge, 1.5)
	c.strokeChamfer(fieldX+0.75, fieldY+0.75, fieldW-1.5, fieldH-1.5, 8, p)
	delPen(p)

	if a.act.err != "" {
		statusIcon(c, fieldX+9, fieldY+fieldH+22, 8, "bad", 0, true)
		c.text(a.act.err, a.fSmall, colRed, fieldX+24, fieldY+fieldH+12, fieldW-24, 40, textOpts{wrap: true})
	} else {
		c.text("Dashes, spaces and capitals don't matter.", a.fSmall, colSteel, fieldX, fieldY+fieldH+12, fieldW, 20, textOpts{align: alignCenter})
	}
	by := float32(384)
	a.btn(c, "activate", "Activate", "primary", winW/2-160, by, 196, 42)
	a.btn(c, "paste", "Paste Key", "secondary", winW/2+48, by, 112, 42)

	// Notes under the panel
	y := float32(474)
	if len(a.act.pending) > 0 {
		c.text("Your file will be checked as soon as you activate.", a.fSmallB, colAmber, 0, y, winW, 20, textOpts{align: alignCenter})
		y += 26
	}
	lp := pen(colSteel, 1.4)
	note := "Your key is checked right here on your computer - no account or internet needed."
	nw, _ := c.measure(note, a.fSmall, winW)
	lx := (winW - nw - 18) / 2
	c.strokeChamfer(lx, y+6, 10, 8, 2, lp)
	c.arc(lx+5, y+6, 3.2, 180, 180, lp)
	delPen(lp)
	c.text(note, a.fSmall, colSteel, lx+18, y, nw+8, 20, textOpts{})

	fy := float32(winH - 34)
	c.text(activateHelpLine, a.fSmall, colSteel, 40, fy-2, 400, 20, textOpts{})
	c.text("v"+appVersion, a.fSmall, colSteel, winW-140, fy-2, 100, 20, textOpts{align: alignFar})
}

func (a *guiApp) drawActivated(c *canvas) {
	a.header(c)
	a.panel(c, 190, 120, winW-380, 330)
	statusIcon(c, winW/2, 196, 40, "fixed", 0, true)
	c.text("You're activated!", a.fTitle, colChrome, 190, 252, winW-380, 38, textOpts{align: alignCenter})
	c.text("Thanks for buying Banger Saver. Your key is saved on this computer, so you won't be asked again.",
		a.fBody, colBlueGrey, 230, 296, winW-460, 46, textOpts{align: alignCenter, wrap: true})
	c.text(license.Mask(a.act.key), a.fSmallB, colSteel, 190, 350, winW-380, 20, textOpts{align: alignCenter})
	lbl := "Start Saving Bangers"
	if len(a.act.pending) > 0 {
		lbl = "Check My File"
	}
	a.btn(c, "continue", lbl, "primary", winW/2-118, 386, 236, 44)
}

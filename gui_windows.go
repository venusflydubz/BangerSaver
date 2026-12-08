//go:build windows

package main

// The Banger Saver app window for Windows: drop zone -> live 9-step checklist
// -> result. Drawn with GDI+ in the Banger Saver look (chrome logo, ice-blue
// glow, dark background). The checker runs in the background and streams
// events to the window.

import (
	_ "embed"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed res/ui/logo_stacked.png
var pngLogoStacked []byte

//go:embed res/ui/logo_wide.png
var pngLogoWide []byte

var (
	user32DLL  = syscall.NewLazyDLL("user32.dll")
	gdi32DLL   = syscall.NewLazyDLL("gdi32.dll")
	shell32DLL = syscall.NewLazyDLL("shell32.dll")
	dwmapiDLL  = syscall.NewLazyDLL("dwmapi.dll")

	pRegisterClassExW         = user32DLL.NewProc("RegisterClassExW")
	pCreateWindowExW          = user32DLL.NewProc("CreateWindowExW")
	pDefWindowProcW           = user32DLL.NewProc("DefWindowProcW")
	pGetMessageW              = user32DLL.NewProc("GetMessageW")
	pTranslateMessage         = user32DLL.NewProc("TranslateMessage")
	pDispatchMessageW         = user32DLL.NewProc("DispatchMessageW")
	pPostQuitMessage          = user32DLL.NewProc("PostQuitMessage")
	pPostMessageW             = user32DLL.NewProc("PostMessageW")
	pShowWindow               = user32DLL.NewProc("ShowWindow")
	pUpdateWindow             = user32DLL.NewProc("UpdateWindow")
	pInvalidateRect           = user32DLL.NewProc("InvalidateRect")
	pBeginPaint               = user32DLL.NewProc("BeginPaint")
	pEndPaint                 = user32DLL.NewProc("EndPaint")
	pGetClientRect            = user32DLL.NewProc("GetClientRect")
	pLoadCursorW              = user32DLL.NewProc("LoadCursorW")
	pSetCursor                = user32DLL.NewProc("SetCursor")
	pLoadImageW               = user32DLL.NewProc("LoadImageW")
	pSetTimer                 = user32DLL.NewProc("SetTimer")
	pKillTimer                = user32DLL.NewProc("KillTimer")
	pSetWindowPos             = user32DLL.NewProc("SetWindowPos")
	pGetDpiForSystem          = user32DLL.NewProc("GetDpiForSystem")
	pGetDpiForWindow          = user32DLL.NewProc("GetDpiForWindow")
	pAdjustWindowRectEx       = user32DLL.NewProc("AdjustWindowRectEx")
	pAdjustWindowRectExForDpi = user32DLL.NewProc("AdjustWindowRectExForDpi")
	pSystemParametersInfoW    = user32DLL.NewProc("SystemParametersInfoW")
	pTrackMouseEvent          = user32DLL.NewProc("TrackMouseEvent")
	pGetKeyState              = user32DLL.NewProc("GetKeyState")
	pSetForegroundWindow      = user32DLL.NewProc("SetForegroundWindow")
	pCreateCompatibleDC       = gdi32DLL.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap   = gdi32DLL.NewProc("CreateCompatibleBitmap")
	pSelectObject             = gdi32DLL.NewProc("SelectObject")
	pBitBlt                   = gdi32DLL.NewProc("BitBlt")
	pDeleteDC                 = gdi32DLL.NewProc("DeleteDC")
	pDeleteObject             = gdi32DLL.NewProc("DeleteObject")
	pDragAcceptFiles          = shell32DLL.NewProc("DragAcceptFiles")
	pDragQueryFileW           = shell32DLL.NewProc("DragQueryFileW")
	pDragFinish               = shell32DLL.NewProc("DragFinish")
	pShellExecuteW            = shell32DLL.NewProc("ShellExecuteW")
	pDwmSetWindowAttribute    = dwmapiDLL.NewProc("DwmSetWindowAttribute")
	pGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy      = 0x0002
	wmPaint        = 0x000F
	wmClose        = 0x0010
	wmEraseBkgnd   = 0x0014
	wmSetCursor    = 0x0020
	wmKeyDown      = 0x0100
	wmTimer        = 0x0113
	wmMouseMove    = 0x0200
	wmLButtonDown  = 0x0201
	wmLButtonUp    = 0x0202
	wmMouseLeave   = 0x02A3
	wmDropFiles    = 0x0233
	wmDpiChanged   = 0x02E0
	wmAppEvent     = 0x8001
	wsCaptionStyle = 0x00C00000 | 0x00080000 | 0x00020000 // caption, sysmenu, minimize box
	wsExAcceptFile = 0x00000010
)

// Logical canvas size (96 dpi). Everything is laid out in these units.
const winW, winH = 880, 600

// Colours (ARGB)
const (
	colBgTop     = 0xFF070A12
	colBgBottom  = 0xFF0C1526
	colPanel     = 0xFF0E1726
	colPanelHi   = 0xFF132036
	colBorder    = 0xFF1F2E46
	colText      = 0xFFEAF0F7
	colText2     = 0xFFA3B1C4
	colText3     = 0xFF66758C
	colIce       = 0xFF4DB8FF
	colIceLight  = 0xFF9AD8FF
	colIceDeep   = 0xFF1E7FD8
	colGreen     = 0xFF38D68E
	colAmber     = 0xFFF6BA45
	colRed       = 0xFFFF6464
	colGrey      = 0xFF4A586E
	colNavyInk   = 0xFF04101E
	phaseHome    = 0
	phaseRunning = 1
	phaseResult  = 2
)

type stepView struct {
	status string // pending running ok fixed note found bad skip
	detail string
}

var severity = map[string]int{"pending": 0, "running": 1, "skip": 2, "ok": 3, "fixed": 4, "note": 5, "found": 6, "bad": 7}

type button struct {
	id         string
	x, y, w, h float32
}

type guiApp struct {
	hwnd     uintptr
	scale    float32
	phase    int
	steps    [10]stepView
	file     string
	folder   string
	index    int
	count    int
	activity string
	results  []fileResult
	notice   string // shown on the home screen (e.g. "no .als files in that folder")

	events   chan Event
	queue    []Event
	lastStep time.Time
	spin     float32

	buttons []button
	hover   string
	pressed string
	tracked bool

	fTitle, fHead, fBody, fBodyB, fSmall, fSmallB, fBtn, fStep *font
	logoStacked, logoWide                                      *image
	cache                                                      map[string]*image
	cursorArrow, cursorHand                                    uintptr
}

var theApp *guiApp

func guiMain(paths []string) {
	if !gdiplusStart() {
		cliMain(paths, true) // very old Windows: fall back to the console version
		return
	}
	a := &guiApp{events: make(chan Event, 4096), cache: map[string]*image{}}
	theApp = a
	sans := []string{"Segoe UI Variable Text", "Segoe UI"}
	semi := []string{"Segoe UI Variable Display Semib", "Segoe UI Semibold", "Segoe UI"}
	a.fTitle = newFont(semi, 27, false)
	a.fHead = newFont(semi, 18, false)
	a.fBody = newFont(sans, 15, false)
	a.fBodyB = newFont(semi, 15, false)
	a.fSmall = newFont(sans, 13, false)
	a.fSmallB = newFont(semi, 13, false)
	a.fBtn = newFont(semi, 14.5, false)
	a.fStep = newFont(semi, 14.5, false)
	a.logoStacked = loadPNG(pngLogoStacked)
	a.logoWide = loadPNG(pngLogoWide)
	a.cursorArrow, _, _ = pLoadCursorW.Call(0, 32512)
	a.cursorHand, _, _ = pLoadCursorW.Call(0, 32649)

	hInst, _, _ := pGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("BangerSaverWindow")
	title, _ := syscall.UTF16PtrFromString("Banger Saver")
	iconBig, _, _ := pLoadImageW.Call(hInst, 1, 1 /*IMAGE_ICON*/, 256, 256, 0)
	iconSmall, _, _ := pLoadImageW.Call(hInst, 1, 1, 32, 32, 0)
	wc := struct {
		cbSize        uint32
		style         uint32
		lpfnWndProc   uintptr
		cbClsExtra    int32
		cbWndExtra    int32
		hInstance     uintptr
		hIcon         uintptr
		hCursor       uintptr
		hbrBackground uintptr
		lpszMenuName  *uint16
		lpszClassName *uint16
		hIconSm       uintptr
	}{style: 0x0003 /*CS_HREDRAW|CS_VREDRAW*/, lpfnWndProc: syscall.NewCallback(wndProc), hInstance: hInst,
		hIcon: iconBig, hCursor: a.cursorArrow, lpszClassName: className, hIconSm: iconSmall}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	dpi := uint32(96)
	if pGetDpiForSystem.Find() == nil {
		d, _, _ := pGetDpiForSystem.Call()
		if d > 0 {
			dpi = uint32(d)
		}
	}
	a.scale = float32(dpi) / 96
	w, h := windowSize(dpi)
	x, y := centerOnWorkArea(w, h)
	hwnd, _, _ := pCreateWindowExW.Call(wsExAcceptFile, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)),
		wsCaptionStyle, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, hInst, 0)
	if hwnd == 0 {
		cliMain(paths, true)
		return
	}
	a.hwnd = hwnd
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(hwnd); d > 0 && uint32(d) != dpi {
			a.applyDpi(uint32(d), nil)
		}
	}
	a.darkTitleBar()
	pDragAcceptFiles.Call(hwnd, 1)
	pShowWindow.Call(hwnd, 1)
	pUpdateWindow.Call(hwnd)
	pSetForegroundWindow.Call(hwnd)

	if len(paths) > 0 { // files dropped onto Banger Saver.exe
		a.start(paths)
	}

	var msg struct {
		hwnd    uintptr
		message uint32
		wParam  uintptr
		lParam  uintptr
		time    uint32
		pt      struct{ x, y int32 }
		private uint32
	}
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

type rect struct{ left, top, right, bottom int32 }

func windowSize(dpi uint32) (int32, int32) {
	r := rect{0, 0, int32(float32(winW) * float32(dpi) / 96), int32(float32(winH) * float32(dpi) / 96)}
	if pAdjustWindowRectExForDpi.Find() == nil {
		pAdjustWindowRectExForDpi.Call(uintptr(unsafe.Pointer(&r)), wsCaptionStyle, 0, wsExAcceptFile, uintptr(dpi))
	} else {
		pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), wsCaptionStyle, 0, wsExAcceptFile)
	}
	return r.right - r.left, r.bottom - r.top
}

func centerOnWorkArea(w, h int32) (int32, int32) {
	var wa rect
	pSystemParametersInfoW.Call(0x0030 /*SPI_GETWORKAREA*/, 0, uintptr(unsafe.Pointer(&wa)), 0)
	x := wa.left + (wa.right-wa.left-w)/2
	y := wa.top + (wa.bottom-wa.top-h)/2
	if x < wa.left {
		x = wa.left
	}
	if y < wa.top {
		y = wa.top
	}
	return x, y
}

// Dark title bar and an ice-blue window border (Windows 10 20H1+ / Windows 11).
func (a *guiApp) darkTitleBar() {
	if dwmapiDLL.Load() != nil {
		return
	}
	on := int32(1)
	if r, _, _ := pDwmSetWindowAttribute.Call(a.hwnd, 20, uintptr(unsafe.Pointer(&on)), 4); r != 0 {
		pDwmSetWindowAttribute.Call(a.hwnd, 19, uintptr(unsafe.Pointer(&on)), 4)
	}
	caption := uint32(0x00120A07) // COLORREF of #070A12
	border := uint32(0x00704A1E)  // #1E4A70
	textCol := uint32(0x00F7F0EA)
	pDwmSetWindowAttribute.Call(a.hwnd, 35, uintptr(unsafe.Pointer(&caption)), 4)
	pDwmSetWindowAttribute.Call(a.hwnd, 34, uintptr(unsafe.Pointer(&border)), 4)
	pDwmSetWindowAttribute.Call(a.hwnd, 36, uintptr(unsafe.Pointer(&textCol)), 4)
}

func (a *guiApp) applyDpi(dpi uint32, suggested *rect) {
	a.scale = float32(dpi) / 96
	a.cache = map[string]*image{}
	if suggested != nil {
		pSetWindowPos.Call(a.hwnd, 0, uintptr(suggested.left), uintptr(suggested.top),
			uintptr(suggested.right-suggested.left), uintptr(suggested.bottom-suggested.top), 0x0014 /*NOZORDER|NOACTIVATE*/)
	} else {
		w, h := windowSize(dpi)
		pSetWindowPos.Call(a.hwnd, 0, 0, 0, uintptr(w), uintptr(h), 0x0016 /*NOMOVE|NOZORDER|NOACTIVATE*/)
	}
	a.invalidate()
}

func (a *guiApp) invalidate() { pInvalidateRect.Call(a.hwnd, 0, 0) }

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	a := theApp
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		a.paint(hwnd)
		return 0
	case wmMouseMove:
		x, y := a.mouse(lParam)
		if !a.tracked {
			tme := struct {
				cbSize, dwFlags uint32
				hwndTrack       uintptr
				dwHoverTime     uint32
			}{dwFlags: 0x2 /*TME_LEAVE*/, hwndTrack: hwnd}
			tme.cbSize = uint32(unsafe.Sizeof(tme))
			pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.tracked = true
		}
		if id := a.hit(x, y); id != a.hover {
			a.hover = id
			a.invalidate()
		}
		return 0
	case wmMouseLeave:
		a.tracked = false
		if a.hover != "" || a.pressed != "" {
			a.hover, a.pressed = "", ""
			a.invalidate()
		}
		return 0
	case wmSetCursor:
		if uint16(lParam&0xFFFF) == 1 /*HTCLIENT*/ {
			if a.hover != "" {
				pSetCursor.Call(a.cursorHand)
			} else {
				pSetCursor.Call(a.cursorArrow)
			}
			return 1
		}
	case wmLButtonDown:
		x, y := a.mouse(lParam)
		a.pressed = a.hit(x, y)
		a.invalidate()
		return 0
	case wmLButtonUp:
		x, y := a.mouse(lParam)
		id := a.hit(x, y)
		p := a.pressed
		a.pressed = ""
		a.invalidate()
		if id != "" && id == p {
			a.action(id)
		}
		return 0
	case wmKeyDown:
		ctrl, _, _ := pGetKeyState.Call(0x11)
		switch {
		case wParam == 'O' && int16(ctrl) < 0 && a.phase != phaseRunning:
			a.action("choose")
		case wParam == 0x0D: // Enter
			a.action(a.primaryAction())
		case wParam == 0x1B && a.phase == phaseResult: // Esc
			a.action("again")
		}
		return 0
	case wmDropFiles:
		a.dropped(wParam)
		return 0
	case wmTimer:
		a.spin = float32(math.Mod(float64(a.spin+9), 360))
		a.pump()
		a.invalidate()
		return 0
	case wmAppEvent:
		a.drain()
		return 0
	case wmDpiChanged:
		a.applyDpi(uint32(wParam&0xFFFF), nil) // resize for the new screen's scaling
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func (a *guiApp) mouse(lParam uintptr) (float32, float32) {
	x := float32(int16(lParam & 0xFFFF))
	y := float32(int16((lParam >> 16) & 0xFFFF))
	return x / a.scale, y / a.scale
}

func (a *guiApp) hit(x, y float32) string {
	for i := len(a.buttons) - 1; i >= 0; i-- {
		b := a.buttons[i]
		if x >= b.x && x < b.x+b.w && y >= b.y && y < b.y+b.h {
			return b.id
		}
	}
	return ""
}

// ---------- Running the checker ----------

func (a *guiApp) start(paths []string) {
	if a.phase == phaseRunning || len(paths) == 0 {
		return
	}
	a.phase = phaseRunning
	a.results = nil
	a.notice = ""
	a.queue = nil
	a.file, a.folder, a.activity = "", "", "Getting ready..."
	a.index, a.count = 0, 0
	for i := range a.steps {
		a.steps[i] = stepView{status: "pending"}
	}
	a.hover, a.pressed = "", ""
	pSetTimer.Call(a.hwnd, 1, 30, 0)
	a.invalidate()
	hwnd := a.hwnd
	events := a.events
	go func() {
		o := &out{quiet: true, sink: func(e Event) {
			events <- e
			pPostMessageW.Call(hwnd, wmAppEvent, 0, 0)
		}}
		runAll(o, paths)
	}()
}

func (a *guiApp) drain() {
	for {
		select {
		case e := <-a.events:
			a.queue = append(a.queue, e)
		default:
			a.pump()
			a.invalidate()
			return
		}
	}
}

// pump applies queued events, pacing the checklist so each step is visible.
func (a *guiApp) pump() {
	gap := 150 * time.Millisecond
	if a.count > 1 {
		gap = 45 * time.Millisecond
	}
	for len(a.queue) > 0 {
		e := a.queue[0]
		since := time.Since(a.lastStep)
		if e.Ev == "step" && since < gap {
			return
		}
		if (e.Ev == "result" || e.Ev == "done") && since < gap*3 && a.count <= 1 {
			return
		}
		a.queue = a.queue[1:]
		a.apply(e)
		if e.Ev == "step" {
			a.lastStep = time.Now()
		}
	}
}

func (a *guiApp) apply(e Event) {
	switch e.Ev {
	case "file":
		a.file, a.folder = filepath.Base(e.Path), filepath.Dir(e.Path)
		a.index, a.count = e.Index, e.Count
		for i := range a.steps {
			a.steps[i] = stepView{status: "pending"}
		}
		a.activity = ""
	case "step":
		for i := 1; i < e.N && i < len(a.steps); i++ {
			if a.steps[i].status == "running" || a.steps[i].status == "pending" {
				a.steps[i].status = "ok"
			}
		}
		if e.N > 0 && e.N < len(a.steps) {
			a.steps[e.N].status = "running"
		}
		if e.N < len(stepNames) {
			a.activity = stepNames[e.N] + "..."
		}
	case "line":
		if e.N <= 0 || e.N >= len(a.steps) {
			return
		}
		s := &a.steps[e.N]
		switch e.Kind {
		case "dim", "say":
			a.activity = e.Text
		case "item":
			if strings.HasSuffix(s.detail, ":") || s.detail == "" {
				s.detail = e.Text
			}
		case "ok", "fixed", "note", "found", "bad", "skip":
			if severity[e.Kind] >= severity[s.status] || s.status == "running" {
				if severity[e.Kind] > severity[s.status] || s.status == "running" {
					s.status = e.Kind
				}
				s.detail = e.Text
			}
		}
	case "result":
		if e.Result != nil {
			for i := 1; i < len(a.steps); i++ {
				if a.steps[i].status == "running" || a.steps[i].status == "pending" {
					a.steps[i].status = "ok"
				}
			}
			a.results = append(a.results, *e.Result)
		}
	case "none":
		a.notice = e.Text
	case "done":
		pKillTimer.Call(a.hwnd, 1)
		if len(a.results) == 0 {
			a.phase = phaseHome
		} else {
			a.phase = phaseResult
		}
		a.hover, a.pressed = "", ""
		pSetForegroundWindow.Call(a.hwnd)
	}
}

func (a *guiApp) dropped(hDrop uintptr) {
	n, _, _ := pDragQueryFileW.Call(hDrop, 0xFFFFFFFF, 0, 0)
	var paths []string
	for i := uintptr(0); i < n; i++ {
		l, _, _ := pDragQueryFileW.Call(hDrop, i, 0, 0)
		buf := make([]uint16, l+1)
		pDragQueryFileW.Call(hDrop, i, uintptr(unsafe.Pointer(&buf[0])), l+1)
		paths = append(paths, syscall.UTF16ToString(buf))
	}
	pDragFinish.Call(hDrop)
	if a.phase != phaseRunning {
		a.start(paths)
	}
}

func (a *guiApp) primaryAction() string {
	switch a.phase {
	case phaseHome:
		return "choose"
	case phaseResult:
		if len(a.results) == 1 {
			r := a.results[0]
			switch {
			case r.FixedPath != "":
				return "showfixed"
			case r.FixableBackupPath != "" && (r.Status == "damaged" || r.Status == "unfixable"):
				return "fixbackup"
			case r.CleanBackupPath != "" && (r.Status == "damaged" || r.Status == "unfixable"):
				return "showclean"
			}
		}
		return "again"
	}
	return ""
}

func shellOpen(hwnd uintptr, path string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	p, _ := syscall.UTF16PtrFromString(path)
	pShellExecuteW.Call(hwnd, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(p)), 0, 0, 1)
}

func (a *guiApp) action(id string) {
	var r fileResult
	if len(a.results) > 0 {
		r = a.results[0]
	}
	switch {
	case id == "choose" || id == "dropzone":
		if a.phase == phaseRunning {
			return
		}
		picked, err := pickFiles(a.hwnd)
		if err != nil {
			a.notice = "The file picker couldn't open (" + err.Error() + "). Drag your .als file onto this window instead."
			a.invalidate()
			return
		}
		if len(picked) > 0 {
			a.start(picked)
		}
	case id == "again":
		a.phase = phaseHome
		a.results = nil
		a.notice = ""
		a.invalidate()
	case id == "showfixed":
		revealFile(r.FixedPath)
	case id == "report":
		if r.ReportPath != "" {
			shellOpen(a.hwnd, r.ReportPath)
		}
	case id == "showclean":
		revealFile(r.CleanBackupPath)
	case id == "shownewest":
		revealFile(r.NewestBackupPath)
	case id == "fixbackup":
		a.start([]string{r.FixableBackupPath})
	case id == "openfolder":
		shellOpen(a.hwnd, r.Folder)
	case strings.HasPrefix(id, "row:"):
		var i int
		fmt.Sscanf(id, "row:%d", &i)
		if i >= 0 && i < len(a.results) {
			rr := a.results[i]
			if rr.FixedPath != "" {
				revealFile(rr.FixedPath)
			} else if rr.ReportPath != "" {
				shellOpen(a.hwnd, rr.ReportPath)
			} else {
				revealFile(rr.Path)
			}
		}
	}
}

// ---------- Painting ----------

func (a *guiApp) paint(hwnd uintptr) {
	var ps struct {
		hdc         uintptr
		fErase      int32
		rcPaint     rect
		fRestore    int32
		fIncUpdate  int32
		rgbReserved [32]byte
	}
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var cr rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
	w, h := uintptr(cr.right), uintptr(cr.bottom)
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, w, h)
	old, _, _ := pSelectObject.Call(mem, bmp)

	c := newCanvas(mem, a.scale)
	a.buttons = a.buttons[:0]
	a.drawBackground(c)
	switch a.phase {
	case phaseHome:
		a.drawHome(c)
	case phaseRunning:
		a.drawRunning(c)
	case phaseResult:
		if len(a.results) == 1 {
			a.drawResult(c, a.results[0])
		} else {
			a.drawResultList(c)
		}
	}
	c.close()

	pBitBlt.Call(hdc, 0, 0, w, h, mem, 0, 0, 0x00CC0020)
	pSelectObject.Call(mem, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (a *guiApp) drawBackground(c *canvas) {
	b := linear(0, 0, 0, winH, colBgTop, colBgBottom)
	c.fillRect(0, 0, winW, winH, b)
	delBrush(b)
	c.glow(winW/2, 70, 470, 190, 0x3A2E9BFF)
	c.glow(winW/2, winH+60, 520, 170, 0x221E7FD8)
}

// logo draws a logo, resized once per size for speed and quality.
func (a *guiApp) logo(c *canvas, im *image, key string, x, y, w float32) float32 {
	if im == nil {
		return 0
	}
	h := w * im.t / im.w
	k := fmt.Sprintf("%s-%.0f-%.2f", key, w, a.scale)
	s, ok := a.cache[k]
	if !ok {
		s = im.scaled(int(w*a.scale+0.5), int(h*a.scale+0.5))
		a.cache[k] = s
	}
	c.image(s, x, y, w, h)
	return h
}

func (a *guiApp) addButton(id string, x, y, w, h float32) {
	a.buttons = append(a.buttons, button{id, x, y, w, h})
}

// btn draws a button: style "primary" (ice blue) or "secondary" (dark).
func (a *guiApp) btn(c *canvas, id, label, style string, x, y, w, h float32) {
	a.addButton(id, x, y, w, h)
	hover, down := a.hover == id, a.pressed == id
	switch style {
	case "primary":
		top, bot := uint32(0xFF6CC8FF), uint32(0xFF2A8DE6)
		if hover {
			top, bot = 0xFF8AD5FF, 0xFF3A9CF0
		}
		if down {
			top, bot = 0xFF3A9CF0, 0xFF1E74C4
		}
		c.glow(x+w/2, y+h/2+4, w/2+18, h/2+14, 0x302E9BFF)
		br := linear(0, y, 0, y+h, top, bot)
		c.fillRound(x, y, w, h, 9, br)
		delBrush(br)
		p := pen(0x55FFFFFF, 1)
		c.strokeRound(x+0.5, y+0.5, w-1, h-1, 8.5, p)
		delPen(p)
		c.text(label, a.fBtn, colNavyInk, x, y, w, h, textOpts{align: alignCenter, valign: alignCenter})
	default:
		fill := uint32(colPanelHi)
		if hover {
			fill = 0xFF1A2B47
		}
		if down {
			fill = 0xFF0F1A2C
		}
		br := solid(fill)
		c.fillRound(x, y, w, h, 9, br)
		delBrush(br)
		bc := uint32(0xFF2A3E5E)
		if hover {
			bc = 0xFF3D6A9C
		}
		p := pen(bc, 1)
		c.strokeRound(x+0.5, y+0.5, w-1, h-1, 8.5, p)
		delPen(p)
		c.text(label, a.fBtn, colText, x, y, w, h, textOpts{align: alignCenter, valign: alignCenter})
	}
}

// statusIcon draws a round status badge with a check, !, x, dash or spinner.
func statusIcon(c *canvas, cx, cy, r float32, status string, spin float32) {
	col := map[string]uint32{"ok": colGreen, "fixed": colIce, "success": colGreen, "note": colAmber, "found": colAmber, "bad": colRed,
		"skip": colGrey, "healthy": colGreen, "partial": colAmber, "unfixable": colAmber, "damaged": colRed,
		"notals": colRed, "error": colRed}[status]
	switch status {
	case "pending":
		p := pen(0xFF34435C, 1.5)
		c.strokeCircle(cx, cy, r-1, p)
		delPen(p)
		return
	case "running":
		p := pen(0xFF22324A, r*0.18)
		c.strokeCircle(cx, cy, r-r*0.1, p)
		delPen(p)
		p = pen(colIce, r*0.18)
		c.arc(cx, cy, r-r*0.1, spin, 110, p)
		delPen(p)
		return
	}
	solidBadge := status == "fixed" || status == "success"
	if solidBadge {
		b := solid(col)
		c.fillCircle(cx, cy, r, b)
		delBrush(b)
	} else {
		b := solid(col&0x00FFFFFF | 0x2A000000)
		c.fillCircle(cx, cy, r, b)
		delBrush(b)
		p := pen(col&0x00FFFFFF|0x90000000, math32max(1, r*0.07))
		c.strokeCircle(cx, cy, r-0.5, p)
		delPen(p)
	}
	ink := col
	if solidBadge {
		ink = colNavyInk
	}
	p := pen(ink, math32max(1.6, r*0.16))
	defer delPen(p)
	switch status {
	case "ok", "fixed", "healthy", "success":
		c.lines([]pointF{{cx - r*0.42, cy + r*0.02}, {cx - r*0.12, cy + r*0.32}, {cx + r*0.44, cy - r*0.32}}, p)
	case "note", "found", "partial", "unfixable":
		c.line(cx, cy-r*0.42, cx, cy+r*0.10, p)
		d := solid(ink)
		c.fillCircle(cx, cy+r*0.38, r*0.10, d)
		delBrush(d)
	case "bad", "damaged", "notals", "error":
		c.line(cx-r*0.32, cy-r*0.32, cx+r*0.32, cy+r*0.32, p)
		c.line(cx+r*0.32, cy-r*0.32, cx-r*0.32, cy+r*0.32, p)
	case "skip":
		c.line(cx-r*0.32, cy, cx+r*0.32, cy, p)
	}
}

func math32max(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func (a *guiApp) panel(c *canvas, x, y, w, h float32) {
	b := solid(0xD90E1726)
	c.fillRound(x, y, w, h, 14, b)
	delBrush(b)
	p := pen(colBorder, 1)
	c.strokeRound(x+0.5, y+0.5, w-1, h-1, 13.5, p)
	delPen(p)
}

// docGlyph draws a small document with a folded corner (the .als file).
func docGlyph(c *canvas, x, y, w, h float32, col uint32, arrow bool) {
	p := pen(col, 2.2)
	f := w * 0.32
	c.lines([]pointF{{x + w - f, y}, {x, y}, {x, y + h}, {x + w, y + h}, {x + w, y + f}, {x + w - f, y}, {x + w - f, y + f}, {x + w, y + f}}, p)
	if arrow {
		cx := x + w/2
		c.line(cx, y+h*0.38, cx, y+h*0.78, p)
		c.lines([]pointF{{cx - w*0.2, y + h*0.60}, {cx, y + h*0.80}, {cx + w*0.2, y + h*0.60}}, p)
	}
	delPen(p)
}

// ---------- Screens ----------

func (a *guiApp) drawHome(c *canvas) {
	lw := float32(392)
	lh := a.logo(c, a.logoStacked, "stacked", (winW-lw)/2, 16, lw)
	y := 16 + lh + 6
	c.text("Rescue Ableton Live projects that won't open.", a.fHead, colText, 0, y, winW, 26, textOpts{align: alignCenter})
	c.text("Fixes “Non-unique list ids” and other ID errors behind “The document is corrupt”.", a.fSmall, colText2, 0, y+28, winW, 20, textOpts{align: alignCenter})

	// Drop zone
	zx, zy, zw, zh := float32(150), y+64, float32(580), float32(168)
	hover := a.hover == "dropzone" || a.hover == "choose"
	fill := uint32(0x144DB8FF)
	border := uint32(0x9A4DB8FF)
	if hover {
		fill, border = 0x224DB8FF, 0xE04DB8FF
	}
	a.addButton("dropzone", zx, zy, zw, zh)
	b := solid(fill)
	c.fillRound(zx, zy, zw, zh, 16, b)
	delBrush(b)
	p := pen(border, 1.6)
	dash := []float32{5, 3.5}
	gp(pGdipSetPenDashArray, p, uintptr(unsafe.Pointer(&dash[0])), uintptr(len(dash)))
	c.strokeRound(zx+1, zy+1, zw-2, zh-2, 15, p)
	delPen(p)
	docGlyph(c, winW/2-14, zy+20, 28, 34, colIceLight, true)
	c.text("Drop your .als file or project folder here", a.fHead, colText, zx, zy+64, zw, 26, textOpts{align: alignCenter})
	a.btn(c, "choose", "Choose File…", "primary", winW/2-86, zy+106, 172, 40)

	if a.notice != "" {
		c.text(a.notice, a.fSmall, colAmber, 80, zy+zh+12, winW-160, 40, textOpts{align: alignCenter, wrap: true})
	}

	// Footer
	lockY := float32(winH - 34)
	lp := pen(colText3, 1.4)
	c.strokeRound(40, lockY+4, 10, 8, 2, lp)
	c.arc(45, lockY+4, 3.2, 180, 180, lp)
	delPen(lp)
	c.text("Your original file is never changed. Repairs are saved as a new “_fixed” copy next to it.", a.fSmall, colText3, 58, lockY-2, 640, 20, textOpts{})
	c.text("v"+appVersion, a.fSmall, colText3, winW-140, lockY-2, 100, 20, textOpts{align: alignFar})
}

func (a *guiApp) header(c *canvas) {
	a.logo(c, a.logoWide, "wide", (winW-250)/2, 14, 250)
}

func (a *guiApp) drawRunning(c *canvas) {
	a.header(c)
	// File card
	a.panel(c, 40, 98, winW-80, 58)
	docGlyph(c, 62, 112, 22, 28, colIceLight, false)
	name := a.file
	if name == "" {
		name = "Getting ready…"
	}
	right := float32(winW - 60)
	if a.count > 1 {
		c.text(fmt.Sprintf("File %d of %d", a.index, a.count), a.fSmallB, colIce, winW-220, 106, 160, 20, textOpts{align: alignFar})
		right = winW - 230
	}
	c.text(name, a.fBodyB, colText, 98, 106, right-98, 22, textOpts{})
	c.text(a.folder, a.fSmall, colText3, 98, 129, winW-160, 18, textOpts{})

	// Steps
	y := float32(172)
	done := 0
	for n := 1; n <= 9; n++ {
		s := a.steps[n]
		rowY := y + float32(n-1)*37
		if s.status == "running" {
			hb := solid(0x124DB8FF)
			c.fillRound(44, rowY+1, winW-88, 34, 8, hb)
			delBrush(hb)
		}
		statusIcon(c, 70, rowY+18, 11, s.status, a.spin)
		tc := uint32(colText)
		if s.status == "pending" {
			tc = colText3
		} else {
			done++
		}
		c.text(fmt.Sprintf("%d. %s", n, stepNames[n]), a.fStep, tc, 92, rowY+7, 240, 22, textOpts{})
		dc := uint32(colText2)
		switch s.status {
		case "found", "note":
			dc = colAmber
		case "bad":
			dc = colRed
		case "fixed":
			dc = colIceLight
		}
		c.text(s.detail, a.fSmall, dc, 330, rowY+8, winW-380, 20, textOpts{})
	}

	// Activity + progress bar
	c.text(a.activity, a.fSmall, colText3, 48, 520, winW-96, 20, textOpts{})
	track := solid(0xFF16233A)
	c.fillRound(48, 548, winW-96, 6, 3, track)
	delBrush(track)
	frac := float32(done) / 9
	if a.count > 1 {
		frac = (float32(a.index-1) + frac) / float32(a.count)
	}
	if frac > 0 {
		fb := linear(48, 0, winW-48, 0, colIceDeep, colIceLight)
		c.fillRound(48, 548, (winW-96)*frac, 6, 3, fb)
		delBrush(fb)
	}
	c.text("Your original file is only read, never changed.", a.fSmall, colText3, 48, 566, winW-96, 20, textOpts{})
}

func statusColor(status string) uint32 {
	switch status {
	case "fixed", "healthy":
		return colGreen
	case "partial", "unfixable":
		return colAmber
	default:
		return colRed
	}
}

func (a *guiApp) drawResult(c *canvas, r fileResult) {
	a.header(c)

	// Status card, sized to the summary text
	_, sumH := c.measure(r.Summary, a.fBody, winW-210)
	cardH := float32(52) + sumH + 34
	if cardH < 120 {
		cardH = 120
	}
	a.panel(c, 40, 96, winW-80, cardH)
	sc := statusColor(r.Status)
	badge := r.Status
	if badge == "fixed" || badge == "healthy" {
		badge = "success"
	}
	c.glow(98, 96+cardH/2, 70, 60, sc&0x00FFFFFF|0x33000000)
	statusIcon(c, 98, 96+cardH/2, 30, badge, 0)
	c.text(r.Headline, a.fTitle, sc, 150, 108, winW-210, 36, textOpts{})
	c.text(r.Summary, a.fBody, colText2, 150, 146, winW-210, sumH+4, textOpts{wrap: true})
	c.text(r.Name, a.fSmall, colText3, 150, 146+sumH+8, winW-210, 18, textOpts{})

	// Step overview (3 x 3)
	gy := 96 + cardH + 16
	for n := 1; n <= 9; n++ {
		col, row := float32((n-1)%3), float32((n-1)/3)
		x := 52 + col*262
		y := gy + row*27
		statusIcon(c, x+8, y+10, 8, overviewStatus(n, r.Status, a.steps[n].status), 0)
		c.text(stepNames[n], a.fSmall, colText2, x+24, y+1, 230, 20, textOpts{})
	}

	// What was changed / found
	var lines []string
	switch {
	case len(r.Changes) > 0:
		lines = r.Changes
	case len(r.Found) > 0:
		lines = r.Found
	}
	lines = append(lines, r.Notes...)
	dy := gy + 3*27 + 12
	if len(lines) > 0 {
		title := "What Banger Saver changed"
		if len(r.Changes) == 0 {
			title = "What Banger Saver found"
		}
		c.text(title, a.fSmallB, colText, 52, dy, 400, 20, textOpts{})
		dy += 22
		shown := 0
		for _, l := range lines {
			if shown == 3 {
				break
			}
			b := solid(colIce)
			c.fillCircle(58, dy+9, 2.2, b)
			delBrush(b)
			c.text(l, a.fSmall, colText2, 68, dy, winW-120, 20, textOpts{})
			dy += 21
			shown++
		}
		if more := len(lines) - shown; more > 0 {
			c.text(fmt.Sprintf("\u2026and %d more \u2013 see the report.", more), a.fSmall, colText3, 68, dy, 400, 20, textOpts{})
		}
	}

	// Bottom: a next-step tip (fixed) or the most useful backup (everything else)
	btnY := float32(winH - 64)
	cardY := btnY - 16 - 56
	switch {
	case r.Status == "fixed" || r.Status == "partial":
		a.panel(c, 40, cardY, winW-80, 56)
		accent := solid(colIce)
		c.fillRound(40, cardY, 4, 56, 2, accent)
		delBrush(accent)
		tip := "Next: open " + filepath.Base(r.FixedPath) + " in Ableton \u2013 it\u2019s in the same folder as your original, so all your samples are found. If it opens, save it and back up the project."
		c.text(tip, a.fSmall, colText2, 60, cardY+9, winW-130, 40, textOpts{wrap: true})
	default:
		bTitle, bName, bID, bLabel := "", "", "", ""
		switch {
		case (r.Status == "damaged" || r.Status == "unfixable") && r.FixableBackup != "":
			bTitle, bName, bID, bLabel = "Newer backup Banger Saver can fix", r.FixableBackup+"  \u00b7  saved "+r.FixableBackupSaved, "fixbackup", "Fix This Backup"
		case r.CleanBackup != "" && r.Status != "healthy":
			bTitle, bName, bID, bLabel = "Your newest clean backup", r.CleanBackup+"  \u00b7  saved "+r.CleanBackupSaved, "showclean", "Show Backup"
		case r.Status == "healthy" && r.NewestBackup != "":
			bTitle, bName, bID, bLabel = "If Ableton still refuses it, try your newest backup", r.NewestBackup, "shownewest", "Show Backup"
		}
		if bID != "" {
			a.panel(c, 40, cardY, winW-80, 56)
			c.text(bTitle, a.fSmallB, colText, 60, cardY+9, 560, 20, textOpts{})
			c.text(bName, a.fSmall, colText2, 60, cardY+29, 560, 20, textOpts{})
			a.btn(c, bID, bLabel, "secondary", winW-60-150, cardY+10, 150, 36)
		}
	}

	// Buttons
	type bdef struct{ id, label string }
	var bs []bdef
	switch r.Status {
	case "fixed", "partial":
		bs = []bdef{{"showfixed", "Show Fixed File"}, {"report", "Open Report"}, {"again", "Check Another File"}}
	case "healthy":
		bs = []bdef{{"again", "Check Another File"}}
	case "notals", "error":
		bs = []bdef{{"again", "Try Another File"}}
		if r.ReportPath != "" {
			bs = append(bs, bdef{"report", "Open Report"})
		}
	default:
		bs = []bdef{{"again", "Check Another File"}}
		if r.ReportPath != "" {
			bs = append(bs, bdef{"report", "Open Report"})
		}
	}
	x := float32(40)
	for i, b := range bs {
		style := "secondary"
		if i == 0 {
			style = "primary"
		}
		a.btn(c, b.id, b.label, style, x, btnY, 178, 42)
		x += 178 + 12
	}
}

// overviewStatus is the icon a step gets on the result screen. On a
// successful repair, the steps that found the problem show as repaired,
// and informational notes (e.g. "no backups") stay neutral.
func overviewStatus(step int, fileStatus, stepStatus string) string {
	if stepStatus == "pending" || stepStatus == "running" || stepStatus == "" {
		stepStatus = "ok"
	}
	if fileStatus == "fixed" || fileStatus == "partial" || fileStatus == "healthy" {
		switch {
		case step >= 3 && step <= 5 && (stepStatus == "found" || stepStatus == "note"):
			if fileStatus != "partial" || step != 5 {
				return "fixed"
			}
		case step == 7 && stepStatus == "note":
			return "skip"
		}
	}
	return stepStatus
}

// rowLine is the second line of a row in the results list.
func rowLine(r fileResult) string {
	if r.Status == "fixed" && r.FixedPath != "" {
		return "Fixed! Saved as " + filepath.Base(r.FixedPath)
	}
	return r.Headline
}

func (a *guiApp) drawResultList(c *canvas) {
	a.header(c)
	counts := map[string]int{}
	for _, r := range a.results {
		counts[r.Status]++
	}
	c.text(fmt.Sprintf("Checked %d files", len(a.results)), a.fTitle, colText, 40, 100, 500, 36, textOpts{})
	var parts []string
	for _, k := range []string{"fixed", "partial", "healthy", "damaged", "unfixable", "notals", "error"} {
		if counts[k] > 0 {
			parts = append(parts, countLabel(k, counts[k]))
		}
	}
	c.text(strings.Join(parts, "  ·  "), a.fBody, colText2, 40, 138, winW-80, 22, textOpts{})

	a.panel(c, 40, 172, winW-80, 330)
	maxRows := 7
	for i, r := range a.results {
		if i == maxRows {
			c.text(fmt.Sprintf("…and %d more. Each problem file has its own report in its folder.", len(a.results)-maxRows),
				a.fSmall, colText3, 60, 172+float32(maxRows)*46+6, winW-120, 20, textOpts{})
			break
		}
		y := 172 + float32(i)*46
		if i > 0 {
			lp := pen(0xFF1A273C, 1)
			c.line(56, y, winW-56, y, lp)
			delPen(lp)
		}
		statusIcon(c, 70, y+23, 11, r.Status, 0)
		c.text(r.Name, a.fBodyB, colText, 92, y+5, 380, 20, textOpts{})
		c.text(rowLine(r), a.fSmall, statusColor(r.Status), 92, y+25, 380, 18, textOpts{})
		label := ""
		switch {
		case r.FixedPath != "":
			label = "Show Fixed File"
		case r.ReportPath != "":
			label = "Open Report"
		}
		if label != "" {
			a.btn(c, fmt.Sprintf("row:%d", i), label, "secondary", winW-60-150, y+7, 150, 32)
		}
	}
	a.btn(c, "again", "Check Another", "primary", 40, winH-64, 178, 42)
	a.btn(c, "openfolder", "Open Folder", "secondary", 230, winH-64, 178, 42)
}

// countLabel describes how many files ended up in one state, e.g. "2 fixed".
func countLabel(status string, n int) string {
	switch status {
	case "partial":
		return fmt.Sprintf("%d partly fixed", n)
	case "healthy":
		return fmt.Sprintf("%d OK", n)
	case "unfixable":
		return fmt.Sprintf("%d can't be fixed", n)
	case "notals":
		return plural(n, "not a Live Set", "not Live Sets")
	case "error":
		return plural(n, "error", "errors")
	}
	return fmt.Sprintf("%d %s", n, status)
}

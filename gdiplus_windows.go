//go:build windows

package main

// A thin layer over GDI+ (built into every Windows) used to draw the app window:
// anti-aliased shapes, gradients, PNG logos and text. No extra DLLs needed.

import (
	"math"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	gdiplusDLL = syscall.NewLazyDLL("gdiplus.dll")
	shlwapiDLL = syscall.NewLazyDLL("shlwapi.dll")

	pGdiplusStartup                  = gdiplusDLL.NewProc("GdiplusStartup")
	pGdipCreateFromHDC               = gdiplusDLL.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics              = gdiplusDLL.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothingMode            = gdiplusDLL.NewProc("GdipSetSmoothingMode")
	pGdipSetTextRenderingHint        = gdiplusDLL.NewProc("GdipSetTextRenderingHint")
	pGdipSetInterpolationMode        = gdiplusDLL.NewProc("GdipSetInterpolationMode")
	pGdipSetPixelOffsetMode          = gdiplusDLL.NewProc("GdipSetPixelOffsetMode")
	pGdipScaleWorldTransform         = gdiplusDLL.NewProc("GdipScaleWorldTransform")
	pGdipCreateSolidFill             = gdiplusDLL.NewProc("GdipCreateSolidFill")
	pGdipCreateLineBrush             = gdiplusDLL.NewProc("GdipCreateLineBrush")
	pGdipDeleteBrush                 = gdiplusDLL.NewProc("GdipDeleteBrush")
	pGdipCreatePen1                  = gdiplusDLL.NewProc("GdipCreatePen1")
	pGdipDeletePen                   = gdiplusDLL.NewProc("GdipDeletePen")
	pGdipSetPenDashStyle             = gdiplusDLL.NewProc("GdipSetPenDashStyle")
	pGdipSetPenDashArray             = gdiplusDLL.NewProc("GdipSetPenDashArray")
	pGdipSetPenStartCap              = gdiplusDLL.NewProc("GdipSetPenStartCap")
	pGdipSetPenEndCap                = gdiplusDLL.NewProc("GdipSetPenEndCap")
	pGdipSetPenLineJoin              = gdiplusDLL.NewProc("GdipSetPenLineJoin")
	pGdipCreatePath                  = gdiplusDLL.NewProc("GdipCreatePath")
	pGdipDeletePath                  = gdiplusDLL.NewProc("GdipDeletePath")
	pGdipAddPathArc                  = gdiplusDLL.NewProc("GdipAddPathArc")
	pGdipAddPathEllipse              = gdiplusDLL.NewProc("GdipAddPathEllipse")
	pGdipClosePathFigure             = gdiplusDLL.NewProc("GdipClosePathFigure")
	pGdipFillPath                    = gdiplusDLL.NewProc("GdipFillPath")
	pGdipDrawPath                    = gdiplusDLL.NewProc("GdipDrawPath")
	pGdipFillRectangle               = gdiplusDLL.NewProc("GdipFillRectangle")
	pGdipFillEllipse                 = gdiplusDLL.NewProc("GdipFillEllipse")
	pGdipDrawEllipse                 = gdiplusDLL.NewProc("GdipDrawEllipse")
	pGdipDrawArc                     = gdiplusDLL.NewProc("GdipDrawArc")
	pGdipDrawLine                    = gdiplusDLL.NewProc("GdipDrawLine")
	pGdipDrawLines                   = gdiplusDLL.NewProc("GdipDrawLines")
	pGdipFillPolygon                 = gdiplusDLL.NewProc("GdipFillPolygon")
	pGdipDrawPolygon                 = gdiplusDLL.NewProc("GdipDrawPolygon")
	pGdipCreatePathGradientFromPath  = gdiplusDLL.NewProc("GdipCreatePathGradientFromPath")
	pGdipSetPathGradientCenterColor  = gdiplusDLL.NewProc("GdipSetPathGradientCenterColor")
	pGdipSetPathGradientSurroundCols = gdiplusDLL.NewProc("GdipSetPathGradientSurroundColorsWithCount")
	pGdipCreateBitmapFromStream      = gdiplusDLL.NewProc("GdipCreateBitmapFromStream")
	pGdipCreateBitmapFromScan0       = gdiplusDLL.NewProc("GdipCreateBitmapFromScan0")
	pGdipGetImageGraphicsContext     = gdiplusDLL.NewProc("GdipGetImageGraphicsContext")
	pGdipGetImageWidth               = gdiplusDLL.NewProc("GdipGetImageWidth")
	pGdipGetImageHeight              = gdiplusDLL.NewProc("GdipGetImageHeight")
	pGdipDrawImageRect               = gdiplusDLL.NewProc("GdipDrawImageRect")
	pGdipDisposeImage                = gdiplusDLL.NewProc("GdipDisposeImage")
	pGdipCreateFontFamilyFromName    = gdiplusDLL.NewProc("GdipCreateFontFamilyFromName")
	pGdipGetGenericFontFamilySans    = gdiplusDLL.NewProc("GdipGetGenericFontFamilySansSerif")
	pGdipCreateFont                  = gdiplusDLL.NewProc("GdipCreateFont")
	pGdipCreateStringFormat          = gdiplusDLL.NewProc("GdipCreateStringFormat")
	pGdipDeleteStringFormat          = gdiplusDLL.NewProc("GdipDeleteStringFormat")
	pGdipSetStringFormatAlign        = gdiplusDLL.NewProc("GdipSetStringFormatAlign")
	pGdipSetStringFormatLineAlign    = gdiplusDLL.NewProc("GdipSetStringFormatLineAlign")
	pGdipSetStringFormatTrimming     = gdiplusDLL.NewProc("GdipSetStringFormatTrimming")
	pGdipSetStringFormatFlags        = gdiplusDLL.NewProc("GdipSetStringFormatFlags")
	pGdipDrawString                  = gdiplusDLL.NewProc("GdipDrawString")
	pGdipMeasureString               = gdiplusDLL.NewProc("GdipMeasureString")
	pSHCreateMemStream               = shlwapiDLL.NewProc("SHCreateMemStream")
)

type rectF struct{ X, Y, W, H float32 }
type pointF struct{ X, Y float32 }

func fl(v float32) uintptr { return uintptr(math.Float32bits(v)) }

func gp(p *syscall.LazyProc, args ...uintptr) uintptr {
	r, _, _ := p.Call(args...)
	return r
}

func gdiplusStart() bool {
	if gdiplusDLL.Load() != nil {
		return false
	}
	in := struct {
		Version                  uint32
		DebugEventCallback       uintptr
		SuppressBackgroundThread int32
		SuppressExternalCodecs   int32
	}{Version: 1}
	var token uintptr
	return gp(pGdiplusStartup, uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&in)), 0) == 0
}

// canvas draws in logical (96-dpi) units; scale maps them to real pixels.
type canvas struct {
	g uintptr
}

func newCanvas(hdc uintptr, scale float32) *canvas {
	var g uintptr
	gp(pGdipCreateFromHDC, hdc, uintptr(unsafe.Pointer(&g)))
	gp(pGdipSetSmoothingMode, g, 4)     // anti-alias
	gp(pGdipSetTextRenderingHint, g, 4) // anti-alias
	gp(pGdipSetInterpolationMode, g, 7) // high-quality bicubic
	gp(pGdipSetPixelOffsetMode, g, 2)   // high quality
	gp(pGdipScaleWorldTransform, g, fl(scale), fl(scale), 0)
	return &canvas{g: g}
}

func (c *canvas) close() { gp(pGdipDeleteGraphics, c.g) }

func solid(argb uint32) uintptr {
	var b uintptr
	gp(pGdipCreateSolidFill, uintptr(argb), uintptr(unsafe.Pointer(&b)))
	return b
}

func linear(x1, y1, x2, y2 float32, c1, c2 uint32) uintptr {
	p1, p2 := pointF{x1, y1}, pointF{x2, y2}
	var b uintptr
	gp(pGdipCreateLineBrush, uintptr(unsafe.Pointer(&p1)), uintptr(unsafe.Pointer(&p2)), uintptr(c1), uintptr(c2), 2 /*TileFlipXY*/, uintptr(unsafe.Pointer(&b)))
	return b
}

func delBrush(b uintptr) { gp(pGdipDeleteBrush, b) }

func pen(argb uint32, width float32) uintptr {
	var p uintptr
	gp(pGdipCreatePen1, uintptr(argb), fl(width), 0 /*UnitWorld*/, uintptr(unsafe.Pointer(&p)))
	gp(pGdipSetPenStartCap, p, 2) // round
	gp(pGdipSetPenEndCap, p, 2)
	gp(pGdipSetPenLineJoin, p, 2)
	return p
}

func delPen(p uintptr) { gp(pGdipDeletePen, p) }

func roundRectPath(x, y, w, h, r float32) uintptr {
	var path uintptr
	gp(pGdipCreatePath, 0, uintptr(unsafe.Pointer(&path)))
	d := r * 2
	gp(pGdipAddPathArc, path, fl(x), fl(y), fl(d), fl(d), fl(180), fl(90))
	gp(pGdipAddPathArc, path, fl(x+w-d), fl(y), fl(d), fl(d), fl(270), fl(90))
	gp(pGdipAddPathArc, path, fl(x+w-d), fl(y+h-d), fl(d), fl(d), fl(0), fl(90))
	gp(pGdipAddPathArc, path, fl(x), fl(y+h-d), fl(d), fl(d), fl(90), fl(90))
	gp(pGdipClosePathFigure, path)
	return path
}

func (c *canvas) fillRect(x, y, w, h float32, brush uintptr) {
	gp(pGdipFillRectangle, c.g, brush, fl(x), fl(y), fl(w), fl(h))
}

func (c *canvas) fillRound(x, y, w, h, r float32, brush uintptr) {
	p := roundRectPath(x, y, w, h, r)
	gp(pGdipFillPath, c.g, brush, p)
	gp(pGdipDeletePath, p)
}

func (c *canvas) strokeRound(x, y, w, h, r float32, pn uintptr) {
	p := roundRectPath(x, y, w, h, r)
	gp(pGdipDrawPath, c.g, pn, p)
	gp(pGdipDeletePath, p)
}

func (c *canvas) fillCircle(cx, cy, r float32, brush uintptr) {
	gp(pGdipFillEllipse, c.g, brush, fl(cx-r), fl(cy-r), fl(2*r), fl(2*r))
}

func (c *canvas) strokeCircle(cx, cy, r float32, pn uintptr) {
	gp(pGdipDrawEllipse, c.g, pn, fl(cx-r), fl(cy-r), fl(2*r), fl(2*r))
}

func (c *canvas) arc(cx, cy, r, start, sweep float32, pn uintptr) {
	gp(pGdipDrawArc, c.g, pn, fl(cx-r), fl(cy-r), fl(2*r), fl(2*r), fl(start), fl(sweep))
}

func (c *canvas) line(x1, y1, x2, y2 float32, pn uintptr) {
	gp(pGdipDrawLine, c.g, pn, fl(x1), fl(y1), fl(x2), fl(y2))
}

func (c *canvas) lines(pts []pointF, pn uintptr) {
	gp(pGdipDrawLines, c.g, pn, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	runtime.KeepAlive(pts)
}

// Cut-corner ("chamfered") shapes, like the angular corners of the logo letters.
func chamferPts(x, y, w, h, cut float32) []pointF {
	return []pointF{{x + cut, y}, {x + w - cut, y}, {x + w, y + cut}, {x + w, y + h - cut},
		{x + w - cut, y + h}, {x + cut, y + h}, {x, y + h - cut}, {x, y + cut}}
}

func (c *canvas) fillPoly(pts []pointF, brush uintptr) {
	gp(pGdipFillPolygon, c.g, brush, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)), 0)
	runtime.KeepAlive(pts)
}

func (c *canvas) strokePoly(pts []pointF, pn uintptr) {
	gp(pGdipDrawPolygon, c.g, pn, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	runtime.KeepAlive(pts)
}

func (c *canvas) fillChamfer(x, y, w, h, cut float32, brush uintptr) {
	c.fillPoly(chamferPts(x, y, w, h, cut), brush)
}
func (c *canvas) strokeChamfer(x, y, w, h, cut float32, pn uintptr) {
	c.strokePoly(chamferPts(x, y, w, h, cut), pn)
}

// glow paints a soft radial light (an ellipse fading to transparent).
func (c *canvas) glow(cx, cy, rx, ry float32, center uint32) {
	var path, brush uintptr
	gp(pGdipCreatePath, 0, uintptr(unsafe.Pointer(&path)))
	gp(pGdipAddPathEllipse, path, fl(cx-rx), fl(cy-ry), fl(2*rx), fl(2*ry))
	gp(pGdipCreatePathGradientFromPath, path, uintptr(unsafe.Pointer(&brush)))
	gp(pGdipSetPathGradientCenterColor, brush, uintptr(center))
	surround := center & 0x00FFFFFF
	count := int32(1)
	gp(pGdipSetPathGradientSurroundCols, brush, uintptr(unsafe.Pointer(&surround)), uintptr(unsafe.Pointer(&count)))
	gp(pGdipFillPath, c.g, brush, path)
	delBrush(brush)
	gp(pGdipDeletePath, path)
}

// ---------- Images ----------

type image struct {
	h    uintptr
	w, t float32 // natural width/height in pixels
}

func loadPNG(data []byte) *image {
	stream, _, _ := pSHCreateMemStream.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	if stream == 0 {
		return nil
	}
	var bmp uintptr
	if gp(pGdipCreateBitmapFromStream, stream, uintptr(unsafe.Pointer(&bmp))) != 0 {
		return nil
	}
	var w, h uint32
	gp(pGdipGetImageWidth, bmp, uintptr(unsafe.Pointer(&w)))
	gp(pGdipGetImageHeight, bmp, uintptr(unsafe.Pointer(&h)))
	return &image{h: bmp, w: float32(w), t: float32(h)}
}

// scaled returns a copy resized once with high quality, so repaints stay fast.
func (im *image) scaled(pxW, pxH int) *image {
	var bmp, g uintptr
	if gp(pGdipCreateBitmapFromScan0, uintptr(pxW), uintptr(pxH), 0, 0xE200B /*32bpp PARGB*/, 0, uintptr(unsafe.Pointer(&bmp))) != 0 {
		return im
	}
	gp(pGdipGetImageGraphicsContext, bmp, uintptr(unsafe.Pointer(&g)))
	gp(pGdipSetInterpolationMode, g, 7)
	gp(pGdipSetPixelOffsetMode, g, 2)
	gp(pGdipSetSmoothingMode, g, 4)
	gp(pGdipDrawImageRect, g, im.h, fl(0), fl(0), fl(float32(pxW)), fl(float32(pxH)))
	gp(pGdipDeleteGraphics, g)
	return &image{h: bmp, w: float32(pxW), t: float32(pxH)}
}

func (c *canvas) image(im *image, x, y, w, h float32) {
	gp(pGdipDrawImageRect, c.g, im.h, fl(x), fl(y), fl(w), fl(h))
}

// ---------- Text ----------

type font struct{ h uintptr }

func newFont(families []string, size float32, bold bool) *font {
	var fam uintptr
	for _, name := range families {
		n, _ := syscall.UTF16PtrFromString(name)
		if gp(pGdipCreateFontFamilyFromName, uintptr(unsafe.Pointer(n)), 0, uintptr(unsafe.Pointer(&fam))) == 0 {
			break
		}
		fam = 0
	}
	if fam == 0 {
		gp(pGdipGetGenericFontFamilySans, uintptr(unsafe.Pointer(&fam)))
	}
	style := uintptr(0)
	if bold {
		style = 1
	}
	var f uintptr
	gp(pGdipCreateFont, fam, fl(size), style, 2 /*UnitPixel*/, uintptr(unsafe.Pointer(&f)))
	return &font{h: f}
}

const (
	alignNear   = 0
	alignCenter = 1
	alignFar    = 2
)

type textOpts struct {
	align, valign int
	wrap          bool
}

func strFormat(o textOpts) uintptr {
	var f uintptr
	gp(pGdipCreateStringFormat, 0, 0, uintptr(unsafe.Pointer(&f)))
	gp(pGdipSetStringFormatAlign, f, uintptr(o.align))
	gp(pGdipSetStringFormatLineAlign, f, uintptr(o.valign))
	if !o.wrap {
		gp(pGdipSetStringFormatFlags, f, 0x1000) // no wrap
		gp(pGdipSetStringFormatTrimming, f, 3)   // ellipsis
	} else {
		gp(pGdipSetStringFormatTrimming, f, 4) // ellipsis at a word break
	}
	return f
}

func (c *canvas) text(s string, f *font, color uint32, x, y, w, h float32, o textOpts) {
	if s == "" {
		return
	}
	u, _ := syscall.UTF16FromString(s)
	r := rectF{x, y, w, h}
	sf := strFormat(o)
	b := solid(color)
	gp(pGdipDrawString, c.g, uintptr(unsafe.Pointer(&u[0])), uintptr(^uint32(0)), f.h, uintptr(unsafe.Pointer(&r)), sf, b)
	runtime.KeepAlive(u)
	delBrush(b)
	gp(pGdipDeleteStringFormat, sf)
}

// measure returns the height wrapped text needs inside width w.
func (c *canvas) measure(s string, f *font, w float32) (float32, float32) {
	if s == "" {
		return 0, 0
	}
	u, _ := syscall.UTF16FromString(s)
	layout := rectF{0, 0, w, 10000}
	var box rectF
	var fitted, lines int32
	sf := strFormat(textOpts{wrap: true})
	gp(pGdipMeasureString, c.g, uintptr(unsafe.Pointer(&u[0])), uintptr(^uint32(0)), f.h, uintptr(unsafe.Pointer(&layout)), sf,
		uintptr(unsafe.Pointer(&box)), uintptr(unsafe.Pointer(&fitted)), uintptr(unsafe.Pointer(&lines)))
	runtime.KeepAlive(u)
	gp(pGdipDeleteStringFormat, sf)
	return box.W, box.H
}

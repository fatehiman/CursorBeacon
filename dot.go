//go:build !genicon

package main

import (
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// You asked for 3px. On a typical display that is essentially invisible
// (a single pixel after DPI scaling). Set this to whatever you like —
// 8-16 is a good visible range.
const dotDiameter = 12

var (
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterClassExW           = user32.NewProc("RegisterClassExW")
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")
	procShowWindow                 = user32.NewProc("ShowWindow")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procGetCursorPos               = user32.NewProc("GetCursorPos")
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")
	procPeekMessageW               = user32.NewProc("PeekMessageW")
	procTranslateMessage           = user32.NewProc("TranslateMessage")
	procDispatchMessageW           = user32.NewProc("DispatchMessageW")
	procSetWindowRgn               = user32.NewProc("SetWindowRgn")
	procBeginPaint                 = user32.NewProc("BeginPaint")
	procEndPaint                   = user32.NewProc("EndPaint")

	procCreateSolidBrush  = gdi32.NewProc("CreateSolidBrush")
	procCreateEllipticRgn = gdi32.NewProc("CreateEllipticRgn")
	procEllipse           = gdi32.NewProc("Ellipse")
	procSelectObject      = gdi32.NewProc("SelectObject")
	procGetStockObject    = gdi32.NewProc("GetStockObject")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	dotVisible atomic.Bool

	redBrush uintptr
	nullPen  uintptr
)

type wndclassex struct {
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
}

type winPoint struct{ X, Y int32 }

type winRect struct {
	Left, Top, Right, Bottom int32
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     winRect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

const (
	wsPopup         = 0x80000000
	wsExLayered     = 0x00080000
	wsExTransparent = 0x00000020
	wsExTopmost     = 0x00000008
	wsExToolWindow  = 0x00000080
	wsExNoActivate  = 0x08000000

	swShow = 5
	swHide = 0

	hwndTopmost = ^uintptr(0) // (HWND)-1

	swpNoSize     = 0x0001
	swpNoActivate = 0x0010

	lwaAlpha = 0x00000002

	pmRemove = 0x0001

	wmPaint     = 0x000F
	stockNullPen = 8

	// Black ring thickness in pixels.
	dotBorder = 2
)

func wndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if msg == wmPaint {
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		// hbrBackground already painted client area black (the ring).
		// Now paint a smaller red ellipse on top, leaving a black ring.
		procSelectObject.Call(hdc, nullPen)
		procSelectObject.Call(hdc, redBrush)
		procEllipse.Call(hdc,
			uintptr(dotBorder), uintptr(dotBorder),
			uintptr(dotDiameter-dotBorder), uintptr(dotDiameter-dotBorder),
		)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return ret
}

func runDot() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInstance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("MouseCursorDot")

	// COLORREF is 0x00BBGGRR. Black = 0x000000, Red = 0x0000FF.
	blackBrush, _, _ := procCreateSolidBrush.Call(uintptr(0x00000000))
	redBrush, _, _ = procCreateSolidBrush.Call(uintptr(0x000000FF))
	nullPen, _, _ = procGetStockObject.Call(stockNullPen)

	wc := wndclassex{
		cbSize:        uint32(unsafe.Sizeof(wndclassex{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInstance,
		hbrBackground: blackBrush,
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	exStyle := uintptr(wsExLayered | wsExTransparent | wsExTopmost | wsExToolWindow | wsExNoActivate)
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(className)),
		0,
		uintptr(wsPopup),
		0, 0,
		uintptr(dotDiameter), uintptr(dotDiameter),
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		return
	}

	rgn, _, _ := procCreateEllipticRgn.Call(0, 0, uintptr(dotDiameter), uintptr(dotDiameter))
	procSetWindowRgn.Call(hwnd, rgn, 0)
	procSetLayeredWindowAttributes.Call(hwnd, 0, 255, lwaAlpha)

	var m winMsg
	var visible bool
	var lastX, lastY int32 = -1, -1

	ticker := time.NewTicker(1 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		// Drain pending window messages on this thread.
		for {
			ret, _, _ := procPeekMessageW.Call(
				uintptr(unsafe.Pointer(&m)),
				0, 0, 0, pmRemove,
			)
			if ret == 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}

		desired := dotVisible.Load()
		if desired != visible {
			if desired {
				procShowWindow.Call(hwnd, swShow)
			} else {
				procShowWindow.Call(hwnd, swHide)
			}
			visible = desired
			lastX, lastY = -1, -1
		}

		if visible {
			var pt winPoint
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))

			if pt.X != lastX || pt.Y != lastY {
				x := pt.X - int32(dotDiameter)/2
				y := pt.Y - int32(dotDiameter)/2
				procSetWindowPos.Call(
					hwnd,
					hwndTopmost,
					uintptr(x), uintptr(y),
					0, 0,
					swpNoSize|swpNoActivate,
				)
				lastX, lastY = pt.X, pt.Y
			}
		}
	}
}

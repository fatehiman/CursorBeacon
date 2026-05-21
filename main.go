//go:build !genicon

package main

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/getlantern/systray"
)

var (
	user32                 = syscall.NewLazyDLL("user32.dll")
	procSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	procGetCursorInfo      = user32.NewProc("GetCursorInfo")

	mAuto  *systray.MenuItem
	mForce *systray.MenuItem
)

const cursorShowing = 0x00000001

type cursorInfo struct {
	cbSize      uint32
	flags       uint32
	hCursor     uintptr
	ptScreenPos struct{ X, Y int32 }
}

func main() {
	procSetProcessDPIAware.Call()
	go runDot()
	systray.Run(onReady, nil)
}

func onReady() {
	systray.SetIcon(iconBlue)
	systray.SetTooltip("Mouse Cursor Keeper")

	mAuto = systray.AddMenuItemCheckbox("Auto-detect hidden cursor", "Show dot only when an app hides the cursor", true)
	mForce = systray.AddMenuItemCheckbox("Force cursor visible", "Always show the dot", false)
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Exit")

	go pollLoop()

	go func() {
		for {
			select {
			case <-mAuto.ClickedCh:
				toggleItem(mAuto)
				apply()
			case <-mForce.ClickedCh:
				toggleItem(mForce)
				apply()
			case <-mQuit.ClickedCh:
				dotVisible.Store(false)
				systray.Quit()
				return
			}
		}
	}()
}

func toggleItem(m *systray.MenuItem) {
	if m.Checked() {
		m.Uncheck()
	} else {
		m.Check()
	}
}

func cursorHidden() bool {
	var ci cursorInfo
	ci.cbSize = uint32(unsafe.Sizeof(ci))
	ret, _, _ := procGetCursorInfo.Call(uintptr(unsafe.Pointer(&ci)))
	if ret == 0 {
		return false
	}
	return ci.hCursor == 0 || ci.flags&cursorShowing == 0
}

func apply() {
	show := false
	if mForce != nil && mForce.Checked() {
		show = true
	} else if mAuto != nil && mAuto.Checked() && cursorHidden() {
		show = true
	}
	if dotVisible.Load() != show {
		dotVisible.Store(show)
		if show {
			systray.SetIcon(iconYellow)
		} else {
			systray.SetIcon(iconBlue)
		}
	}
}

func pollLoop() {
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		apply()
	}
}

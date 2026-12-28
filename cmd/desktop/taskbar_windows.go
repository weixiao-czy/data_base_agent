package main

import (
	"context"

	"golang.org/x/sys/windows"
)

// Wails sets ICON_SMALL for the caption. Give the shell a separate, larger
// resource for the taskbar and Alt+Tab instead of enlarging the caption icon.
func init() {
	installTaskbarIcon = func(context.Context) {
		_ = windows.EnumWindows(windows.NewCallback(setLargeIcon), nil)
	}
}

func setLargeIcon(hwnd windows.HWND, _ uintptr) uintptr {
	var pid uint32
	windows.GetWindowThreadProcessId(hwnd, &pid)
	if pid != windows.GetCurrentProcessId() {
		return 1
	}
	var class [64]uint16
	n, err := windows.GetClassName(hwnd, &class[0], int32(len(class)))
	if err != nil || windows.UTF16ToString(class[:n]) != windowClass {
		return 1
	}
	var module windows.Handle
	if windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &module) != nil {
		return 0
	}
	const (
		mainIcon   = 3 // tools/build/resources.go
		imageIcon  = 1
		loadShared = 0x8000
		setIcon    = 0x0080
		iconBig    = 1
	)
	user := windows.NewLazySystemDLL("user32.dll")
	icon, _, _ := user.NewProc("LoadImageW").Call(uintptr(module), mainIcon, imageIcon, 64, 64, loadShared)
	if icon != 0 {
		user.NewProc("SendMessageW").Call(uintptr(hwnd), setIcon, iconBig, icon)
	}
	return 0
}

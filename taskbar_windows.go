//go:build windows

package main

import (
"syscall"
"unsafe"
)

var (
tbUser32     = syscall.NewLazyDLL("user32.dll")
tbFindWinW   = tbUser32.NewProc("FindWindowW")
tbGetLongW   = tbUser32.NewProc("GetWindowLongW")
tbSetLongW   = tbUser32.NewProc("SetWindowLongW")
tbShowWin    = tbUser32.NewProc("ShowWindow")
tbSetWinPos  = tbUser32.NewProc("SetWindowPos")
)

// прячет окно из таскбара и Alt-Tab: WS_EX_TOOLWINDOW вместо WS_EX_APPWINDOW
func hideAppFromTaskbar(title string) {
ptr, _ := syscall.UTF16PtrFromString(title)
hwnd, _, _ := tbFindWinW.Call(0, uintptr(unsafe.Pointer(ptr)))
if hwnd == 0 {
return
}
const (
WS_EX_APPWINDOW  = 0x00040000
WS_EX_TOOLWINDOW = 0x00000080
)
tbShowWin.Call(hwnd, 0) // SW_HIDE
// GWL_EXSTYLE = -20, используем ^uintptr(19) = NOT 19
ex, _, _ := tbGetLongW.Call(hwnd, ^uintptr(19))
ex = (ex &^ WS_EX_APPWINDOW) | WS_EX_TOOLWINDOW
tbSetLongW.Call(hwnd, ^uintptr(19), ex)
tbSetWinPos.Call(hwnd, 0, 0, 0, 0, 0, 0x0001|0x0002|0x0004|0x0010|0x0020)
tbShowWin.Call(hwnd, 8) // SW_SHOWNA — показать без кражи фокуса
}
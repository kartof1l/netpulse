//go:build windows

package main

import (
"strings"
"syscall"
"unsafe"
)

var (
k32h                = syscall.NewLazyDLL("kernel32.dll")
u32h                = syscall.NewLazyDLL("user32.dll")
pEnumWindows        = u32h.NewProc("EnumWindows")
pGetClassNameW      = u32h.NewProc("GetClassNameW")
pGetWndProcId       = u32h.NewProc("GetWindowThreadProcessId")
pShowWindow         = u32h.NewProc("ShowWindow")
pGetWindowTextW     = u32h.NewProc("GetWindowTextW")
pOpenProcess        = k32h.NewProc("OpenProcess")
pQueryFullImageName = k32h.NewProc("QueryFullProcessImageNameW")
pCloseHandle        = k32h.NewProc("CloseHandle")
)

func processImage(pid uint32) string {
h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid))
if h == 0 {
return ""
}
defer pCloseHandle.Call(h)
var buf [260]uint16
size := uint32(260)
r, _, _ := pQueryFullImageName.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
if r == 0 {
return ""
}
return syscall.UTF16ToString(buf[:size])
}

func hideZapretConsoles(keyword string) {
kw := strings.ToLower(keyword)
cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
var cls [64]uint16
pGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&cls[0])), 64)
if strings.ToLower(syscall.UTF16ToString(cls[:])) != "consolewindowclass" {
return 1
}
var pid uint32
pGetWndProcId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
img := strings.ToLower(processImage(pid))
var ttl [256]uint16
pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&ttl[0])), 256)
title := strings.ToLower(syscall.UTF16ToString(ttl[:]))
if strings.Contains(img, kw) || strings.Contains(title, kw) || strings.Contains(img, "winws") || strings.Contains(title, "winws") {
pShowWindow.Call(hwnd, 0)
}
return 1
})
pEnumWindows.Call(cb, 0)
}
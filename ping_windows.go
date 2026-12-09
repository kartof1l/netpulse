//go:build windows

package main

import (
"encoding/binary"
"net"
"sync"
"syscall"
"time"
"unsafe"
)

var (
iphlpapi        = syscall.NewLazyDLL("iphlpapi.dll")
pIcmpCreateFile = iphlpapi.NewProc("IcmpCreateFile")
pIcmpSendEcho   = iphlpapi.NewProc("IcmpSendEcho")
icmpOnce        sync.Once
icmpHandle      uintptr
icmpOK          bool
icmpBufPool     = sync.Pool{New: func() interface{} { b := make([]byte, 512); return &b }}
)

func initICMP() {
h, _, _ := pIcmpCreateFile.Call()
if h == 0 || h == ^uintptr(0) {
icmpOK = false
return
}
icmpHandle = h
icmpOK = true
}

func icmpPing(ip net.IP) int {
icmpOnce.Do(initICMP)
ip4 := ip.To4()
if ip4 == nil {
return -1
}
if !icmpOK {
return tcpFallback(ip)
}
addr := binary.LittleEndian.Uint32(ip4)
req := [8]byte{'n', 'e', 't', 'p', 'u', 'l', 's', 'e'}
bp := icmpBufPool.Get().(*[]byte)
buf := *bp
r, _, _ := pIcmpSendEcho.Call(
icmpHandle, uintptr(addr),
uintptr(unsafe.Pointer(&req[0])), 8, 0,
uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 1000,
)
if r == 0 || binary.LittleEndian.Uint32(buf[4:8]) != 0 {
icmpBufPool.Put(bp)
return tcpFallback(ip)
}
rtt := int(binary.LittleEndian.Uint32(buf[8:12]))
icmpBufPool.Put(bp)
return rtt
}

func tcpFallback(ip net.IP) int {
start := time.Now()
c, err := net.DialTimeout("tcp", net.JoinHostPort(ip.String(), "443"), 1200*time.Millisecond)
if err != nil {
return -1
}
_ = c.Close()
return int(time.Since(start).Milliseconds())
}
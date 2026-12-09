//go:build !windows

package main

import (
"net"
"time"
)

func icmpPing(ip net.IP) int {
start := time.Now()
c, err := net.DialTimeout("tcp", net.JoinHostPort(ip.String(), "443"), 1200*time.Millisecond)
if err != nil {
return -1
}
_ = c.Close()
return int(time.Since(start).Milliseconds())
}
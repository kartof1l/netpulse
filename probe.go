package main

import (
"context"
"crypto/tls"
"fmt"
"io"
"net"
"net/http"
"net/http/httptrace"
"os/exec"
"regexp"
"syscall"
"runtime"
"strconv"
"strings"
"sync"
"time"
)

type Stage struct {
OK     bool   `json:"ok"`
Kind   string `json:"kind"`
MS     int64  `json:"ms"`
Detail string `json:"detail,omitempty"`
}

type Chain struct {
Gateway Stage `json:"gateway"`
ISP     Stage `json:"isp"`
}

type TargetProbe struct {
DNS  Stage `json:"dns"`
TCP  Stage `json:"tcp"`
TLS  Stage `json:"tls"`
HTTP Stage `json:"http"`
}

func skip() Stage { return Stage{Kind: "skip", Detail: "пропущено"} }

var httpClient = &http.Client{
Timeout: 6 * time.Second,
Transport: &http.Transport{
MaxIdleConns:        64,
MaxIdleConnsPerHost: 2,
IdleConnTimeout:     30 * time.Second,
TLSHandshakeTimeout: 3 * time.Second,
DisableCompression:  true,
ForceAttemptHTTP2:   true,
},
CheckRedirect: func(req *http.Request, via []*http.Request) error {
if len(via) >= 3 {
return http.ErrUseLastResponse
}
return nil
},
}

var bufPool = sync.Pool{New: func() interface{} {
b := make([]byte, 8192)
return &b
}}

type dnsEntry struct {
ip net.IP
at time.Time
}

var dnsCache sync.Map

func resolveHost(host string) (net.IP, error) {
if v, ok := dnsCache.Load(host); ok {
e := v.(dnsEntry)
if time.Since(e.at) < 20*time.Second {
return e.ip, nil
}
}
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()
ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
if err != nil {
return nil, err
}
var ip net.IP
for _, x := range ips {
if x.IP.To4() != nil {
ip = x.IP
break
}
}
if ip == nil && len(ips) > 0 {
ip = ips[0].IP
}
if ip == nil {
return nil, fmt.Errorf("no ip")
}
dnsCache.Store(host, dnsEntry{ip, time.Now()})
return ip, nil
}

func pingHost(host string) int {
ip, err := resolveHost(host)
if err != nil || isBlocked(ip) {
return -1
}
return icmpPing(ip)
}

func isBlocked(ip net.IP) bool {
return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}

var cycleN int64

func maybeRefreshConns() {
cycleN++
if cycleN%5 == 0 {
httpClient.CloseIdleConnections()
}
}

func classifyErr(err error, ms int64) Stage {
if ne, ok := err.(net.Error); ok && ne.Timeout() {
return Stage{Kind: "timeout", MS: ms}
}
s := err.Error()
switch {
case strings.Contains(s, "refused"):
return Stage{OK: true, Kind: "refused", MS: ms}
case strings.Contains(s, "unreachable"), strings.Contains(s, "no route"):
return Stage{Kind: "unreachable", MS: ms}
default:
return Stage{Kind: "error", MS: ms, Detail: s}
}
}

func tcpDial(host, port string) Stage {
start := time.Now()
c, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 1500*time.Millisecond)
ms := time.Since(start).Milliseconds()
if err != nil {
return classifyErr(err, ms)
}
_ = c.Close()
return Stage{OK: true, Kind: "ok", MS: ms}
}

func probeTarget(host string) (TargetProbe, float64, bool) {
p := TargetProbe{DNS: skip(), TCP: skip(), TLS: skip(), HTTP: skip()}

if ip, rerr := resolveHost(host); rerr == nil && isBlocked(ip) {
p.DNS = Stage{OK: false, Kind: "blocked", Detail: "заблокировано локально (hosts/DNS)"}
p.HTTP = Stage{OK: false, Kind: "blocked", Detail: "домен указывает на " + ip.String()}
return p, 0, false
}

var dnsStart, connStart, tlsStart time.Time
var dnsMS, connMS, tlsMS, ttfb int64
dnsOK, connOK, tlsOK := true, true, true
var reused bool
start := time.Now()

tr := &httptrace.ClientTrace{
DNSStart:             func(httptrace.DNSStartInfo) { dnsStart = time.Now() },
DNSDone:              func(i httptrace.DNSDoneInfo) { dnsMS = time.Since(dnsStart).Milliseconds(); dnsOK = i.Err == nil },
ConnectStart:         func(string, string) { connStart = time.Now() },
ConnectDone:          func(_, _ string, err error) { connMS = time.Since(connStart).Milliseconds(); connOK = err == nil },
TLSHandshakeStart:    func() { tlsStart = time.Now() },
TLSHandshakeDone:     func(_ tls.ConnectionState, err error) { tlsMS = time.Since(tlsStart).Milliseconds(); tlsOK = err == nil },
GotConn:              func(i httptrace.GotConnInfo) { reused = i.Reused },
GotFirstResponseByte: func() { ttfb = time.Since(start).Milliseconds() },
}

req, err := http.NewRequest(http.MethodGet, "https://"+host+"/", nil)
if err != nil {
p.HTTP = Stage{Kind: "error", Detail: err.Error()}
return p, 0, false
}
req.Header.Set("User-Agent", "NetPulse/2.0")
req.Header.Set("Range", "bytes=0-8191")
req = req.WithContext(httptrace.WithClientTrace(req.Context(), tr))

resp, err := httpClient.Do(req)
if err != nil {
p.HTTP = classifyErr(err, time.Since(start).Milliseconds())
return p, 0, false
}
defer resp.Body.Close()

bp := bufPool.Get().(*[]byte)
buf := *bp
t0 := time.Now()
nread, _ := io.CopyBuffer(io.Discard, io.LimitReader(resp.Body, 8192), buf)
el := time.Since(t0).Seconds()
bufPool.Put(bp)

kbps, ok := 0.0, false
if nread > 0 {
if el < 0.004 {
el = 0.004
}
kbps = float64(nread) / 1024 / el
ok = true
}

if reused {
p.DNS = Stage{OK: true, Kind: "ok", Detail: "keep-alive"}
p.TCP = Stage{OK: true, Kind: "ok", MS: connMS, Detail: "keep-alive"}
p.TLS = Stage{OK: true, Kind: "ok", Detail: "keep-alive"}
} else {
if dnsOK {
p.DNS = Stage{OK: true, Kind: "ok", MS: dnsMS}
} else {
p.DNS = Stage{Kind: "dns_error", MS: dnsMS}
}
if connOK {
p.TCP = Stage{OK: true, Kind: "ok", MS: connMS}
} else {
p.TCP = Stage{Kind: "timeout", MS: connMS}
}
if tlsOK {
p.TLS = Stage{OK: true, Kind: "ok", MS: tlsMS}
} else {
p.TLS = Stage{Kind: "tls_error", MS: tlsMS}
}
}

kind := "ok"
if resp.StatusCode >= 500 {
kind = "http_error"
}
p.HTTP = Stage{OK: resp.StatusCode < 500, Kind: kind, MS: ttfb, Detail: fmt.Sprintf("HTTP %d", resp.StatusCode)}

return p, kbps, ok
}

func detectGateway() string {
var out []byte
var err error
if runtime.GOOS == "windows" {
cmd := exec.Command("route", "print", "-4", "0.0.0.0")
cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
out, err = cmd.Output()
} else {
out, err = exec.Command("sh", "-c", "ip route show default 2>/dev/null").Output()
}
if err != nil {
return ""
}
s := string(out)
if runtime.GOOS == "windows" {
if m := regexp.MustCompile(`(?m)^\s*0\.0\.0\.0\s+0\.0\.0\.0\s+(\d+\.\d+\.\d+\.\d+)`).FindStringSubmatch(s); m != nil {
return m[1]
}
return ""
}
if m := regexp.MustCompile(`default via (\d+\.\d+\.\d+\.\d+)`).FindStringSubmatch(s); m != nil {
return m[1]
}
return ""
}

func probeGateway(gw string) Stage {
if gw == "" {
return Stage{OK: true, Kind: "unknown", Detail: "шлюз не определён"}
}
if isVPNRange(gw) {
return Stage{OK: true, Kind: "unknown", Detail: "VPN-шлюз " + gw + " (не опрашивается)"}
}
for _, port := range []string{"80", "443", "53"} {
st := tcpDial(gw, port)
if st.Kind == "ok" || st.Kind == "refused" {
st.Detail = "шлюз " + gw
return st
}
}
return Stage{Kind: "timeout", Detail: "шлюз " + gw + " молчит"}
}

func probeISP() Stage {
a := tcpDial("1.1.1.1", "443")
if a.OK {
a.Detail = "внешний мир отвечает"
return a
}
b := tcpDial("8.8.8.8", "443")
if b.OK {
b.Detail = "внешний мир отвечает"
return b
}
return Stage{Kind: "timeout", MS: a.MS + b.MS, Detail: "наружу не ходит"}
}

func isVPNRange(ip string) bool {
p := strings.Split(ip, ".")
if len(p) < 2 {
return false
}
a, _ := strconv.Atoi(p[0])
b, _ := strconv.Atoi(p[1])
if a == 25 {
return true
}
if a == 100 && b >= 64 && b <= 127 {
return true
}
return false
}
func detectVPN() (active bool, via bool) {
ifaces, err := net.Interfaces()
if err != nil {
return false, false
}
kw := []string{"wireguard", "openvpn", "tap", "zerotier", "vpn", "hamachi", "tailscale"}
for _, i := range ifaces {
if i.Flags&net.FlagUp == 0 {
continue
}
n := strings.ToLower(i.Name)
match := false
for _, k := range kw {
if strings.Contains(n, k) {
match = true
break
}
}
if !match {
continue
}
addrs, _ := i.Addrs()
for _, ad := range addrs {
if ipn, ok := ad.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLoopback() {
active = true
break
}
}
if active {
break
}
}
if !active {
return false, false
}
gw := detectGateway()
if gw == "" {
return active, false
}
return active, isVPNRange(gw)
}
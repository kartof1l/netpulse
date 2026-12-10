package main

import (
"bytes"
"encoding/binary"
"fmt"
"image/color"
"strconv"
"strings"
"time"

"fyne.io/systray"
wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

var digits = map[byte][]string{
'0': {"111", "101", "101", "101", "111"},
'1': {"010", "110", "010", "010", "111"},
'2': {"111", "001", "111", "100", "111"},
'3': {"111", "001", "111", "001", "111"},
'4': {"101", "101", "111", "001", "001"},
'5': {"111", "100", "111", "001", "111"},
'6': {"111", "100", "111", "101", "111"},
'7': {"111", "001", "010", "100", "100"},
'8': {"111", "101", "111", "101", "111"},
'9': {"111", "101", "111", "001", "111"},
'-': {"000", "000", "111", "000", "000"},
}

var zapMenuItem *systray.MenuItem
var autoMenuItem *systray.MenuItem

func startTray(a *App) { systray.Run(func() { onTrayReady(a) }, onTrayExit) }
func stopTray()        { systray.Quit() }

func autoTitle() string {
if autostartState() == "on" {
return "Автозапуск: ВКЛ"
}
return "Автозапуск: выкл"
}

func onTrayReady(a *App) {
systray.SetIcon(makePingIcon(-1, color.RGBA{128, 128, 128, 255}))
systray.SetTooltip("NetPulse")
zapMenuItem = systray.AddMenuItem("Zapret: —", "Включить/выключить zapret")
autoMenuItem = systray.AddMenuItem(autoTitle(), "Автозапуск с Windows (вкл/выкл)")
mShow := systray.AddMenuItem("Показать NetPulse", "Развернуть окно")
mQuit := systray.AddMenuItem("Выход", "Закрыть NetPulse")

go func() {
for range zapMenuItem.ClickedCh {
a.ToggleZapret()
}
}()
go func() {
for range autoMenuItem.ClickedCh {
if autostartState() == "on" {
_ = autostartSet(false)
} else {
_ = autostartSet(true)
}
autoMenuItem.SetTitle(autoTitle())
}
}()
go func() {
for range mShow.ClickedCh {
wruntime.WindowShow(a.ctx)
wruntime.WindowUnminimise(a.ctx)
}
}()
go func() {
<-mQuit.ClickedCh
wruntime.Quit(a.ctx)
}()
go trayLoop(a)
}

func onTrayExit() {}

func trayLoop(a *App) {
for {
host, name := activeTarget(a)
ms := pingHost(host)
_, kbps, ok := probeTarget(host)
c := speedColor(kbps, ok)
systray.SetIcon(makePingIcon(ms, c))
if ms < 0 {
systray.SetTooltip(fmt.Sprintf("%s — нет ответа", name))
} else {
systray.SetTooltip(fmt.Sprintf("%s: %d ms · %.0f KB/s", name, ms, kbps))
}
if zapMenuItem != nil {
if z := a.GetZapret(); z.Running {
zapMenuItem.SetTitle("Zapret: ВКЛ")
} else {
zapMenuItem.SetTitle("Zapret: выкл")
}
}
if autoMenuItem != nil {
autoMenuItem.SetTitle(autoTitle())
}
time.Sleep(3 * time.Second)
}
}

func activeTarget(a *App) (string, string) {
title := strings.ToLower(getForegroundWindowTitle())
for _, t := range a.GetConfig().Targets {
if strings.Contains(title, strings.ToLower(t.Name)) {
return t.Host, t.Name
}
}
switch {
case strings.Contains(title, "dota"):
return "dota2.com", "Dota 2"
case strings.Contains(title, "telegram"):
return "telegram.org", "Telegram"
case strings.Contains(title, "chrome"), strings.Contains(title, "firefox"), strings.Contains(title, "edge"):
return "google.com", "Браузер"
}
return "google.com", "Интернет"
}

func speedColor(kbps float64, ok bool) color.RGBA {
if !ok {
return color.RGBA{128, 128, 128, 255}
}
switch {
case kbps >= 500:
return color.RGBA{46, 204, 113, 255}
case kbps >= 200:
return color.RGBA{125, 211, 252, 255}
case kbps >= 80:
return color.RGBA{255, 179, 71, 255}
default:
return color.RGBA{255, 77, 109, 255}
}
}

func digitNeighbor(buf [][]bool, s, x, y int) bool {
for dy := -1; dy <= 1; dy++ {
for dx := -1; dx <= 1; dx++ {
if dx == 0 && dy == 0 {
continue
}
ny, nx := y+dy, x+dx
if ny >= 0 && ny < s && nx >= 0 && nx < s && buf[ny][nx] {
return true
}
}
}
return false
}

func makePingIcon(ms int, c color.RGBA) []byte {
const s = 32
buf := make([][]bool, s)
for i := range buf {
buf[i] = make([]bool, s)
}
text := "--"
if ms >= 0 {
text = strconv.Itoa(ms)
if ms > 999 {
text = "999"
}
}
n := len(text)
gw, gh, gap := 3, 5, 1
totalW := n*gw + (n-1)*gap
scale := 6
for scale > 1 && (totalW*scale > 30 || gh*scale > 30) {
scale--
}
w, h := totalW*scale, gh*scale
ox, oy := (s-w)/2, (s-h)/2
for ci := 0; ci < n; ci++ {
g := digits[text[ci]]
for ry := 0; ry < gh; ry++ {
for rx := 0; rx < gw; rx++ {
if g[ry][rx] != '1' {
continue
}
for dy := 0; dy < scale; dy++ {
for dx := 0; dx < scale; dx++ {
X := ox + ci*(gw+gap)*scale + rx*scale + dx
Y := oy + ry*scale + dy
if X >= 0 && X < s && Y >= 0 && Y < s {
buf[Y][X] = true
}
}
}
}
}
}
px := make([]byte, s*s*4)
for y := 0; y < s; y++ {
for x := 0; x < s; x++ {
o := (y*s + x) * 4
if buf[y][x] {
px[o], px[o+1], px[o+2], px[o+3] = c.R, c.G, c.B, 255
} else if digitNeighbor(buf, s, x, y) {
px[o], px[o+1], px[o+2], px[o+3] = 0, 0, 0, 255
}
}
}
return packICO(px)
}

func packICO(px []byte) []byte {
const s = 32
xor := make([]byte, s*s*4)
for y := 0; y < s; y++ {
for x := 0; x < s; x++ {
src := (y*s + x) * 4
dst := ((s-1-y)*s + x) * 4
xor[dst], xor[dst+1], xor[dst+2], xor[dst+3] = px[src+2], px[src+1], px[src], px[src+3]
}
}
and := make([]byte, s*4)
bmpSize := 40 + len(xor) + len(and)
var b bytes.Buffer
binary.Write(&b, binary.LittleEndian, uint16(0))
binary.Write(&b, binary.LittleEndian, uint16(1))
binary.Write(&b, binary.LittleEndian, uint16(1))
b.WriteByte(byte(s))
b.WriteByte(byte(s))
b.WriteByte(0)
b.WriteByte(0)
binary.Write(&b, binary.LittleEndian, uint16(1))
binary.Write(&b, binary.LittleEndian, uint16(32))
binary.Write(&b, binary.LittleEndian, uint32(bmpSize))
binary.Write(&b, binary.LittleEndian, uint32(22))
binary.Write(&b, binary.LittleEndian, uint32(40))
binary.Write(&b, binary.LittleEndian, int32(s))
binary.Write(&b, binary.LittleEndian, int32(s*2))
binary.Write(&b, binary.LittleEndian, uint16(1))
binary.Write(&b, binary.LittleEndian, uint16(32))
binary.Write(&b, binary.LittleEndian, uint32(0))
binary.Write(&b, binary.LittleEndian, uint32(len(xor)+len(and)))
binary.Write(&b, binary.LittleEndian, int32(0))
binary.Write(&b, binary.LittleEndian, int32(0))
binary.Write(&b, binary.LittleEndian, uint32(0))
binary.Write(&b, binary.LittleEndian, uint32(0))
b.Write(xor)
b.Write(and)
return b.Bytes()
}
package main

import (
"context"
"encoding/json"
"fmt"
"os"
"os/exec"
"path/filepath"
"strings"
"sync"
"syscall"
"time"

wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type Pos struct {
X float64 `json:"x"`
Y float64 `json:"y"`
}
type NodeGamma struct {
A string `json:"a"`
B string `json:"b"`
C string `json:"c"`
}
type Target struct {
ID      string  `json:"id"`
Name    string  `json:"name"`
Host    string  `json:"host"`
X       float64 `json:"x"`
Y       float64 `json:"y"`
Builtin bool    `json:"builtin"`
}
type SavedView struct {
Name    string `json:"name"`
Payload string `json:"payload"`
}
type Config struct {
Targets []Target             `json:"targets"`
Views   []SavedView          `json:"views"`
Nodes      map[string]NodeGamma `json:"nodes"`
Chain      map[string]Pos       `json:"chain"`
ZapretPath string               `json:"zapret_path"`
ZapretAuto bool                 `json:"zapret_auto"`
}
type Metrics struct {
RTT   int64   `json:"rtt"`
KBps  float64 `json:"kbps"`
Loss  float64 `json:"loss"`
Rate  float64 `json:"rate"`
Lat   float64 `json:"lat"`
Stab  float64 `json:"stab"`
Score float64 `json:"score"`
Level string  `json:"level"`
Up    bool    `json:"up"`
}
type TargetState struct {
Target
Probe   TargetProbe `json:"probe"`
Verdict Verdict     `json:"verdict"`
History []float64   `json:"history"`
Metrics Metrics     `json:"metrics"`
}
type VPNInfo struct {
Active bool `json:"active"`
Via    bool `json:"via"`
}

type State struct {
TS        int64         `json:"ts"`
Up        bool          `json:"up"`
Chain     Chain         `json:"chain"`
Targets   []TargetState `json:"targets"`
Global    Verdict       `json:"global"`
MaxKBps   float64       `json:"max_kbps"`
MaxKBpsAt int64         `json:"max_kbps_at"`
VPN       VPNInfo       `json:"vpn"`
}

type App struct {
ctx       context.Context
cfgMu     sync.Mutex
cfg       Config
stateMu   sync.Mutex
latest    State
hist      map[string][]float64
succ      map[string][]bool
spd       map[string]float64
spdMu     sync.Mutex
maxKBps    float64
maxKBpsAt  int64
zapretMu   sync.Mutex
zapretProc *os.Process
zapretOn   bool
}

func cfgDir() string {
d, err := os.UserConfigDir()
if err != nil {
d, _ = os.UserHomeDir()
}
return filepath.Join(d, "netpulse")
}
func configPath() string { return filepath.Join(cfgDir(), "config.json") }

func defaultChain() map[string]Pos {
return map[string]Pos{"you": {0.04, 0.5}, "gw": {0.18, 0.5}, "isp": {0.32, 0.5}, "net": {0.46, 0.5}}
}
func defaultTargets() []Target {
base := []Target{
{ID: "google", Name: "Google", Host: "google.com", Builtin: true},
{ID: "youtube", Name: "YouTube", Host: "youtube.com", Builtin: true},
{ID: "telegram", Name: "Telegram", Host: "telegram.org", Builtin: true},
{ID: "steam", Name: "Steam", Host: "store.steampowered.com", Builtin: true},
{ID: "github", Name: "GitHub", Host: "github.com", Builtin: true},
{ID: "cloudflare", Name: "Cloudflare", Host: "cloudflare.com", Builtin: true},
{ID: "dota", Name: "Dota 2", Host: "dota2.com", Builtin: true},
}
for i := range base {
base[i].X = 0.88
base[i].Y = 0.10 + float64(i)*0.133
}
return base
}

func NewApp() *App {
a := &App{hist: map[string][]float64{}, succ: map[string][]bool{}, spd: map[string]float64{}}
a.cfg = Config{Targets: defaultTargets(), Nodes: map[string]NodeGamma{}, Chain: defaultChain()}
if b, err := os.ReadFile(configPath()); err == nil {
var c Config
if json.Unmarshal(b, &c) == nil && len(c.Targets) > 0 {
a.cfg = c
}
}
if a.cfg.Nodes == nil {
a.cfg.Nodes = map[string]NodeGamma{}
}
if a.cfg.Chain == nil {
a.cfg.Chain = defaultChain()
}
for k, v := range defaultChain() {
if _, ok := a.cfg.Chain[k]; !ok {
a.cfg.Chain[k] = v
}
}
return a
}

func (a *App) saveConfig() {
_ = os.MkdirAll(cfgDir(), 0755)
b, _ := json.MarshalIndent(a.cfg, "", "  ")
_ = os.WriteFile(configPath(), b, 0644)
}

func (a *App) startup(ctx context.Context) {
a.ctx = ctx
go startTray(a)
go func() {
time.Sleep(900 * time.Millisecond)
hideAppFromTaskbar("NetPulse")
}()
a.cfgMu.Lock()
zapAuto := a.cfg.ZapretAuto && a.cfg.ZapretPath != ""
a.cfgMu.Unlock()
if zapAuto {
go func() { _ = a.startZapret() }()
}
go func() {
for {
st := a.collect()
a.stateMu.Lock()
a.latest = st
a.stateMu.Unlock()
wruntime.EventsEmit(ctx, "state", st)
time.Sleep(4 * time.Second)
}
}()
}
func (a *App) shutdown(ctx context.Context) { stopTray(); a.stopZapret() }

func (a *App) GetState() State {
a.stateMu.Lock()
defer a.stateMu.Unlock()
return a.latest
}
func (a *App) GetConfig() Config {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
return a.cfg
}
func (a *App) GetHostname() string {
h, err := os.Hostname()
if err != nil || h == "" {
return "МОЙ ПК"
}
return h
}

func clamp01(v float64) float64 {
if v < 0 {
return 0
}
if v > 1 {
return 1
}
return v
}
func slug(s string) string {
s = strings.ToLower(s)
var b strings.Builder
for _, r := range s {
if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
b.WriteRune(r)
} else {
b.WriteRune('-')
}
}
out := strings.Trim(b.String(), "-")
if out == "" {
out = fmt.Sprintf("t%d", time.Now().UnixNano())
}
return out
}

func (a *App) AddTarget(name, host string) Target {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
host = strings.TrimSpace(host)
if host == "" {
return Target{}
}
if name == "" {
name = host
}
id := slug(name)
for _, t := range a.cfg.Targets {
if t.ID == id {
id = fmt.Sprintf("%s-%d", id, time.Now().Unix()%1000)
}
}
t := Target{ID: id, Name: name, Host: host, X: 0.6, Y: 0.5}
a.cfg.Targets = append(a.cfg.Targets, t)
a.saveConfig()
return t
}
func (a *App) UpdateTarget(id, name, host string) bool {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
for i := range a.cfg.Targets {
if a.cfg.Targets[i].ID == id {
if name != "" {
a.cfg.Targets[i].Name = name
}
if host != "" {
a.cfg.Targets[i].Host = host
}
a.saveConfig()
return true
}
}
return false
}
func (a *App) RemoveTarget(id string) bool {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
for i := range a.cfg.Targets {
if a.cfg.Targets[i].ID == id {
a.cfg.Targets = append(a.cfg.Targets[:i], a.cfg.Targets[i+1:]...)
a.saveConfig()
return true
}
}
return false
}
func (a *App) RestoreTargets(ts []Target) {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
for _, t := range ts {
found := false
for _, e := range a.cfg.Targets {
if e.ID == t.ID {
found = true
}
}
if !found {
a.cfg.Targets = append(a.cfg.Targets, t)
}
}
a.saveConfig()
}
func (a *App) MoveTarget(id string, x, y float64) {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
for i := range a.cfg.Targets {
if a.cfg.Targets[i].ID == id {
a.cfg.Targets[i].X = clamp01(x)
a.cfg.Targets[i].Y = clamp01(y)
a.saveConfig()
return
}
}
}
func (a *App) MoveChain(id string, x, y float64) {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
a.cfg.Chain[id] = Pos{clamp01(x), clamp01(y)}
a.saveConfig()
}
func (a *App) SaveView(name, payload string) {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
for i := range a.cfg.Views {
if a.cfg.Views[i].Name == name {
a.cfg.Views[i].Payload = payload
a.saveConfig()
return
}
}
a.cfg.Views = append(a.cfg.Views, SavedView{name, payload})
a.saveConfig()
}
func (a *App) GetViews() []SavedView {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
return a.cfg.Views
}
func (a *App) DeleteView(name string) {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
for i := range a.cfg.Views {
if a.cfg.Views[i].Name == name {
a.cfg.Views = append(a.cfg.Views[:i], a.cfg.Views[i+1:]...)
a.saveConfig()
return
}
}
}
func (a *App) SetNodeGamma(id, ca, cb, cc string) {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
a.cfg.Nodes[id] = NodeGamma{ca, cb, cc}
a.saveConfig()
}
func (a *App) ClearNodeGamma(id string) {
a.cfgMu.Lock()
defer a.cfgMu.Unlock()
delete(a.cfg.Nodes, id)
a.saveConfig()
}
func (a *App) ExportLog() string {
path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
Title:           "Сохранить лог NetPulse",
DefaultFilename: "netpulse-log.json",
Filters:         []wruntime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
})
if err != nil || path == "" {
return ""
}
a.stateMu.Lock()
st := a.latest
a.stateMu.Unlock()
b, _ := json.MarshalIndent(map[string]interface{}{"exportedAt": time.Now().Format(time.RFC3339), "state": st}, "", "  ")
if os.WriteFile(path, b, 0644) != nil {
return ""
}
return path
}

// кольцевой буфер: переиспользуем underlying array, без роста аллокаций
func pushFloat(h []float64, v float64) []float64 {
if len(h) < 40 {
return append(h, v)
}
copy(h, h[1:])
h[39] = v
return h
}
func pushBool(h []bool, v bool) []bool {
if len(h) < 10 {
return append(h, v)
}
copy(h, h[1:])
h[9] = v
return h
}

func (a *App) collect() State {
a.cfgMu.Lock()
tgs := append([]Target(nil), a.cfg.Targets...)
a.cfgMu.Unlock()
maybeRefreshConns()

var chain Chain
var wg sync.WaitGroup
wg.Add(2)
go func() { defer wg.Done(); chain.Gateway = probeGateway(detectGateway()) }()
go func() { defer wg.Done(); chain.ISP = probeISP() }()
vpnActive, vpnVia := detectVPN()

n := len(tgs)
probes := make([]TargetProbe, n)
kbps := make([]float64, n)
rtts := make([]int64, n)
ups := make([]bool, n)
for i, t := range tgs {
wg.Add(1)
go func(i int, t Target) {
defer wg.Done()
p, k, ok := probeTarget(t.Host)
probes[i] = p
r := pingHost(t.Host)
icmpOK := r >= 0
if icmpOK {
rtts[i] = int64(r)
} else if p.HTTP.OK {
rtts[i] = p.HTTP.MS
} else {
rtts[i] = 0
}
ups[i] = p.HTTP.OK
a.spdMu.Lock()
if !ups[i] {
k = 0
delete(a.spd, t.Host)
} else if ok && k > 0 {
if prev := a.spd[t.Host]; prev > 0 {
k = prev*0.6 + k*0.4
}
a.spd[t.Host] = k
} else {
k = a.spd[t.Host]
}
a.spdMu.Unlock()
kbps[i] = k
}(i, t)
}
wg.Wait()

allDNSDead, upCount := true, 0
for _, p := range probes {
if p.DNS.OK {
allDNSDead = false
}
}
metrics := make([]Metrics, n)
for i := range tgs {
a.succ[tgs[i].ID] = pushBool(a.succ[tgs[i].ID], ups[i])
s := a.succ[tgs[i].ID]
fail := 0
for _, v := range s {
if !v {
fail++
}
}
loss := float64(fail) / float64(len(s))
up := ups[i]
rateN, rttN, score := 0.0, 1.0, 0.0
if up {
rateN = clamp01(kbps[i] / 200)
rttN = clamp01(float64(rtts[i]) / 400)
score = 0.5*rateN + 0.3*(1-rttN) + 0.2*(1-loss)
}
level := "bad"
if score > 0.66 {
level = "good"
} else if score > 0.33 {
level = "warn"
}
metrics[i] = Metrics{rtts[i], kbps[i], loss, rateN, 1 - rttN, 1 - loss, score, level, up}
if up {
upCount++
}
}
up := chain.ISP.OK || upCount > 0

now := time.Now().UnixMilli()
for i := range tgs {
if kbps[i] > a.maxKBps {
a.maxKBps = kbps[i]
a.maxKBpsAt = now
}
}

st := State{TS: now, Up: up, Chain: chain, MaxKBps: a.maxKBps, MaxKBpsAt: a.maxKBpsAt, VPN: VPNInfo{Active: vpnActive, Via: vpnVia}}
for i, t := range tgs {
ts := TargetState{Target: t, Probe: probes[i], Metrics: metrics[i]}
ts.Verdict = diagnose(probes[i], chain, allDNSDead, up)
a.hist[t.ID] = pushFloat(a.hist[t.ID], kbps[i])
ts.History = a.hist[t.ID]
st.Targets = append(st.Targets, ts)
}
st.Global = globalVerdict(chain, st.Targets, up)
return st
}
func uiPath() string { return filepath.Join(cfgDir(), "ui.json") }

func (a *App) GetUI() string {
b, err := os.ReadFile(uiPath())
if err != nil {
return ""
}
return string(b)
}

func (a *App) SaveUI(payload string) {
_ = os.MkdirAll(cfgDir(), 0755)
_ = os.WriteFile(uiPath(), []byte(payload), 0644)
}
func NewFeature() string {
    return "Hello"
}
type ZapretState struct {
Path    string `json:"path"`
Auto    bool   `json:"auto"`
Running bool   `json:"running"`
}

func (a *App) GetZapret() ZapretState {
a.cfgMu.Lock()
p := a.cfg.ZapretPath
auto := a.cfg.ZapretAuto
a.cfgMu.Unlock()
a.zapretMu.Lock()
run := a.zapretOn
a.zapretMu.Unlock()
return ZapretState{Path: p, Auto: auto, Running: run}
}

func (a *App) PickZapretFile() string {
path, err := wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
Title:   "Выбери файл zapret (exe / bat / cmd)",
Filters: []wruntime.FileFilter{{DisplayName: "Программы", Pattern: "*.exe;*.bat;*.cmd"}},
})
if err != nil || path == "" {
return ""
}
a.cfgMu.Lock()
a.cfg.ZapretPath = path
a.saveConfig()
a.cfgMu.Unlock()
return path
}

func (a *App) SetZapretAuto(on bool) {
a.cfgMu.Lock()
a.cfg.ZapretAuto = on
a.saveConfig()
a.cfgMu.Unlock()
}

func (a *App) startZapret() error {
a.cfgMu.Lock()
p := a.cfg.ZapretPath
a.cfgMu.Unlock()
if p == "" {
return fmt.Errorf("файл zapret не выбран")
}
a.stopZapret()
a.zapretMu.Lock()
defer a.zapretMu.Unlock()
var cmd *exec.Cmd
low := strings.ToLower(p)
if strings.HasSuffix(low, ".bat") || strings.HasSuffix(low, ".cmd") {
cmd = exec.Command("cmd.exe", "/c", p)
} else {
cmd = exec.Command(p)
}
cmd.Dir = filepath.Dir(p)
cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
if err := cmd.Start(); err != nil {
return err
}
a.zapretProc = cmd.Process
go func() {
kw := strings.ToLower(filepath.Base(filepath.Dir(p)))
for _, d := range []time.Duration{300 * time.Millisecond, 1 * time.Second, 2 * time.Second, 4 * time.Second} {
time.Sleep(d)
hideZapretConsoles(kw)
}
}()
a.zapretOn = true
go func() {
_ = cmd.Wait()
a.zapretMu.Lock()
a.zapretProc = nil
a.zapretMu.Unlock()
}()
return nil
}

func (a *App) stopZapret() {
a.zapretMu.Lock()
pid := 0
if a.zapretProc != nil {
pid = a.zapretProc.Pid
a.zapretProc = nil
}
a.zapretOn = false
a.zapretMu.Unlock()
if pid > 0 {
killHidden("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", pid))
}
killHidden("taskkill", "/F", "/IM", "winws.exe", "/T")
}

func killHidden(args ...string) {
c := exec.Command(args[0], args[1:]...)
c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
_ = c.Run()
}

func (a *App) ToggleZapret() ZapretState {
a.zapretMu.Lock()
run := a.zapretOn
a.zapretMu.Unlock()
if run {
a.stopZapret()
} else {
_ = a.startZapret()
}
return a.GetZapret()
}
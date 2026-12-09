from pathlib import Path
import os

print("=== NetPulse setup: записываю Go-файлы ===")
os.chdir(r"Z:\GoPro\netpulse\netpulse")

files = {}

# ============ main.go ============
files["main.go"] = """package main

import (
\t"embed"
\t"github.com/wailsapp/wails/v2"
\t"github.com/wailsapp/wails/v2/pkg/options"
\t"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
\tapp := NewApp()
\terr := wails.Run(&options.App{
\t\tTitle:  "NetPulse",
\t\tWidth:  1280,
\t\tHeight: 800,
\t\tAssetServer: &assetserver.Options{Assets: assets},
\t\tOnStartup:  app.startup,
\t\tOnShutdown: app.shutdown,
\t\tBind: []interface{}{app},
\t})
\tif err != nil {
\t\tprintln("Error:", err.Error())
\t}
}
"""

# ============ app.go ============
files["app.go"] = '''package main

import (
\t"context"
\t"encoding/json"
\t"os"
\t"path/filepath"
\t"sync"
\t"time"
)

type Target struct {
\tID      string  `json:"id"`
\tName    string  `json:"name"`
\tHost    string  `json:"host"`
\tX       float64 `json:"x"`
\tY       float64 `json:"y"`
\tBuiltin bool    `json:"builtin"`
}

type ChainLink struct {
\tFrom string `json:"from"`
\tTo   string `json:"to"`
}

type Config struct {
\tTargets    []Target    `json:"targets"`
\tChainLinks []ChainLink `json:"chain"`
}

type App struct {
\tctx      context.Context
\tconfig   Config
\tmu       sync.Mutex
\tisWidget bool
}

func defaultTargets() []Target {
\treturn []Target{
\t\t{ID: "google", Name: "Google", Host: "google.com", X: 0.5, Y: 0.3, Builtin: true},
\t\t{ID: "github", Name: "GitHub", Host: "github.com", X: 0.3, Y: 0.6, Builtin: true},
\t\t{ID: "cloudflare", Name: "Cloudflare", Host: "cloudflare.com", X: 0.7, Y: 0.6, Builtin: true},
\t\t{ID: "telegram", Name: "Telegram", Host: "telegram.org", X: 0.6, Y: 0.8, Builtin: true},
\t\t{ID: "steam", Name: "Steam", Host: "store.steampowered.com", X: 0.2, Y: 0.2, Builtin: true},
\t\t{ID: "youtube", Name: "YouTube", Host: "youtube.com", X: 0.8, Y: 0.3, Builtin: true},
\t}
}

func defaultChain() []ChainLink {
\treturn []ChainLink{
\t\t{From: "pc", To: "router"},
\t\t{From: "router", To: "isp"},
\t\t{From: "isp", To: "google"},
\t\t{From: "isp", To: "github"},
\t\t{From: "isp", To: "cloudflare"},
\t\t{From: "isp", To: "telegram"},
\t\t{From: "isp", To: "steam"},
\t\t{From: "isp", To: "youtube"},
\t}
}

func NewApp() *App {
\treturn &App{
\t\tconfig: Config{
\t\t\tTargets:    defaultTargets(),
\t\t\tChainLinks: defaultChain(),
\t\t},
\t}
}

func (a *App) startup(ctx context.Context) {
\ta.ctx = ctx
\ta.loadConfig()
}

func (a *App) shutdown(ctx context.Context) {
\ta.saveConfig()
}

func configPath() string {
\tdir, _ := os.UserConfigDir()
\tif dir == "" {
\t\tdir, _ = os.UserHomeDir()
\t}
\treturn filepath.Join(dir, "netpulse", "config.json")
}

func (a *App) loadConfig() {
\tdata, err := os.ReadFile(configPath())
\tif err != nil {
\t\treturn
\t}
\tvar cfg Config
\tif json.Unmarshal(data, &cfg) == nil && len(cfg.Targets) > 0 {
\t\ta.mu.Lock()
\t\ta.config = cfg
\t\ta.mu.Unlock()
\t}
}

func (a *App) saveConfig() {
\ta.mu.Lock()
\tcfg := a.config
\ta.mu.Unlock()
\tos.MkdirAll(filepath.Dir(configPath()), 0755)
\tdata, err := json.MarshalIndent(cfg, "", "  ")
\tif err != nil {
\t\treturn
\t}
\tos.WriteFile(configPath(), data, 0644)
}

func (a *App) Greet(name string) string {
\treturn "Hello " + name + "!"
}

func (a *App) GetTargets() []Target {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\treturn a.config.Targets
}

func (a *App) GetChainLinks() []ChainLink {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\treturn a.config.ChainLinks
}

func (a *App) AddTarget(name, host string) error {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\tid := "custom_" + time.Now().Format("20060102150405")
\ta.config.Targets = append(a.config.Targets, Target{
\t\tID:      id,
\t\tName:    name,
\t\tHost:    host,
\t\tX:       0.5,
\t\tY:       0.5,
\t\tBuiltin: false,
\t})
\treturn nil
}

func (a *App) RemoveTarget(id string) error {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\tfor i, t := range a.config.Targets {
\t\tif t.ID == id && !t.Builtin {
\t\t\ta.config.Targets = append(a.config.Targets[:i], a.config.Targets[i+1:]...)
\t\t\tbreak
\t\t}
\t}
\tfor i := len(a.config.ChainLinks) - 1; i >= 0; i-- {
\t\tif a.config.ChainLinks[i].From == id || a.config.ChainLinks[i].To == id {
\t\t\ta.config.ChainLinks = append(a.config.ChainLinks[:i], a.config.ChainLinks[i+1:]...)
\t\t}
\t}
\treturn nil
}

func (a *App) UpdateTargetPosition(id string, x, y float64) error {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\tfor i, t := range a.config.Targets {
\t\tif t.ID == id {
\t\t\ta.config.Targets[i].X = x
\t\t\ta.config.Targets[i].Y = y
\t\t\tbreak
\t\t}
\t}
\treturn nil
}
'''

# ============ widget_windows.go ============
files["widget_windows.go"] = """//go:build windows

package main

func setupWidget(title string) {}
func cleanupWidget() {}
func getForegroundWindowTitle() string { return "" }
func placeOnDesktop(title string) {}
func setWidgetPos(title string, x, y int) {}
"""

# ============ widget_other.go ============
files["widget_other.go"] = """//go:build !windows

package main

func setupWidget(title string) {}
func cleanupWidget() {}
func getForegroundWindowTitle() string { return "" }
func placeOnDesktop(title string) {}
func setWidgetPos(title string, x, y int) {}
"""

# Записываем все файлы
for name, content in files.items():
    path = Path(name)
    path.write_text(content, encoding="utf-8")
    print(f"  OK: {name} ({len(content)} bytes)")

print("\\n=== Все Go-файлы записаны! ===")
print("Теперь запусти: wails dev")

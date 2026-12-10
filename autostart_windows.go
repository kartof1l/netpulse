//go:build windows

package main

import (
"os"
"os/exec"
"path/filepath"
"strings"
"syscall"
)

const autoTaskName = "NetPulse"

func runHiddenPS(ps string) (string, error) {
cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", ps)
cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
out, err := cmd.Output()
return strings.TrimSpace(string(out)), err
}

func autostartState() string {
out, _ := runHiddenPS("(Get-ScheduledTask -TaskName '" + autoTaskName + "' -ErrorAction SilentlyContinue).State")
switch out {
case "Ready", "Running":
return "on"
case "Disabled":
return "off"
default:
return "missing"
}
}

func projectRoot() string {
exe, err := os.Executable()
if err == nil {
d := filepath.Dir(exe)
if filepath.Base(d) == "bin" {
return filepath.Dir(filepath.Dir(d))
}
}
wd, _ := os.Getwd()
return wd
}

func writeLauncher() string {
root := projectRoot()
exe, _ := os.Executable()
if exe == "" {
exe = filepath.Join(root, "build", "bin", "netpulse.exe")
}
dir := filepath.Dir(exe)
launcher := filepath.Join(root, "start-netpulse.ps1")
content := "$exe = '" + exe + "'\r\n" +
"$dir = '" + dir + "'\r\n" +
"$waited = 0\r\n" +
"while (-not (Get-Process explorer -ErrorAction SilentlyContinue) -and $waited -lt 120) { Start-Sleep -Seconds 2; $waited += 2 }\r\n" +
"Start-Sleep -Seconds 8\r\n" +
"if (-not (Get-Process netpulse -ErrorAction SilentlyContinue)) { Start-Process -FilePath $exe -WorkingDirectory $dir }\r\n"
_ = os.WriteFile(launcher, []byte(content), 0644)
return launcher
}

func autostartSet(on bool) error {
if !on {
if autostartState() == "missing" {
return nil
}
_, err := runHiddenPS("Disable-ScheduledTask -TaskName '" + autoTaskName + "' | Out-Null")
return err
}
launcher := writeLauncher()
ps := "$a=New-ScheduledTaskAction -Execute 'powershell.exe' -Argument '-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File \"" + launcher + "\"' -WorkingDirectory '" + projectRoot() + "';" +
"$t=New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME;$t.Delay='PT10S';" +
"$p=New-ScheduledTaskPrincipal -UserId $env:USERNAME -LogonType Interactive -RunLevel Highest;" +
"$s=New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -StartWhenAvailable -ExecutionTimeLimit ([TimeSpan]::Zero);$s.StopIfGoingOnBatteries=$false;" +
"Register-ScheduledTask -TaskName '" + autoTaskName + "' -Action $a -Trigger $t -Principal $p -Settings $s -Force | Out-Null"
_, err := runHiddenPS(ps)
return err
}
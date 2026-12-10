$exe = 'Z:\GoPro\netpulse\netpulse\build\bin\netpulse.exe'
$dir = 'Z:\GoPro\netpulse\netpulse\build\bin'
$waited = 0
while (-not (Get-Process explorer -ErrorAction SilentlyContinue) -and $waited -lt 120) {
    Start-Sleep -Seconds 2
    $waited += 2
}
Start-Sleep -Seconds 8
if (-not (Get-Process netpulse -ErrorAction SilentlyContinue)) {
    Start-Process -FilePath $exe -WorkingDirectory $dir
}
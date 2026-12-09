# Installs "Banger Saver <version> Setup.exe" silently on a real Windows machine
# (GitHub Actions), checks everything it sets up, opens the installed app
# (screenshot win-6-installed.png: the activation screen of the real release
# build), then uninstalls and checks everything is gone.
param(
  [string]$Setup,
  [string]$Version = "1.2"
)
$log = "windows-installer.log"
function Log($m) { Write-Host $m; Add-Content -Path $log -Value $m }
Set-Content -Path $log -Value "Banger Saver - Windows installer test"
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$fail = 0
function Check($ok, $what) { if ($ok) { Log "PASS: $what" } else { Log "FAIL: $what"; $script:fail = 1 } }
function Shot($file) {
  try {
    $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
    $bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.CopyFromScreen($b.Location, [System.Drawing.Point]::Empty, $b.Size)
    $bmp.Save((Join-Path $PWD $file), [System.Drawing.Imaging.ImageFormat]::Png)
    Log "screenshot: $file"
  } catch { Log "screenshot failed: $_" }
}
# Runs the app in its command-line mode and returns what it printed.
function RunApp($exe, $arguments) {
  $out = Join-Path $PWD "app-out.txt"
  $p = Start-Process -FilePath $exe -ArgumentList $arguments -RedirectStandardOutput $out -Wait -PassThru -NoNewWindow
  $text = Get-Content $out -Raw
  return @{ code = $p.ExitCode; text = "$text".Trim() }
}

$setupPath = (Resolve-Path $Setup).Path
$dir = "C:\Program Files\Venus Fly\Banger Saver"
$exe = Join-Path $dir "Banger Saver.exe"
$uninstKey = "HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Banger Saver"
$verbKey = "HKLM:\Software\Classes\SystemFileAssociations\.als\shell\BangerSaver"
$startMenu = Join-Path $env:ProgramData "Microsoft\Windows\Start Menu\Programs\Banger Saver"
$desktop = Join-Path $env:PUBLIC "Desktop\Banger Saver.lnk"

Log "== Installer file"
$info = (Get-Item $setupPath).VersionInfo
Log ("  " + $info.ProductName + " / " + $info.CompanyName + " / " + $info.FileDescription)
Check ($info.CompanyName -eq "Venus Fly") "installer says it's from Venus Fly"
Log ("  size: {0:N1} MB" -f ((Get-Item $setupPath).Length / 1MB))

Log "== Silent install"
$p = Start-Process -FilePath $setupPath -ArgumentList "/S" -Wait -PassThru
Check ($p.ExitCode -eq 0) "installer finished (exit $($p.ExitCode))"
Check (Test-Path $exe) "Banger Saver.exe is in Program Files\Venus Fly\Banger Saver"
Check (Test-Path (Join-Path $dir "HOW TO USE Banger Saver.txt")) "how-to guide installed"
Check (Test-Path (Join-Path $dir "License Agreement.txt")) "license agreement installed"
Check (Test-Path (Join-Path $dir "Uninstall Banger Saver.exe")) "uninstaller installed"
Check (Test-Path (Join-Path $startMenu "Banger Saver.lnk")) "Start menu shortcut"
Check (Test-Path $desktop) "desktop shortcut"
$reg = Get-ItemProperty $uninstKey -ErrorAction SilentlyContinue
Check ($reg -and $reg.DisplayVersion -eq $Version -and $reg.Publisher -eq "Venus Fly") "listed in Settings > Apps as Banger Saver $Version by Venus Fly"
$cmd = (Get-ItemProperty "$verbKey\command" -ErrorAction SilentlyContinue).'(default)'
Log "  right-click command: $cmd"
Check ($cmd -like "*Banger Saver.exe*%1*") "right-click .als > Fix with Banger Saver"
$fv = (Get-Item $exe).VersionInfo
Check ($fv.ProductVersion -like "$Version*") "installed app is version $Version ($($fv.ProductVersion))"

Log "== The installed app is the real (release) build"
$env:BANGERSAVER_LICENSE_DIR = Join-Path $PWD "license-installed"
Remove-Item -Recurse -Force $env:BANGERSAVER_LICENSE_DIR -ErrorAction SilentlyContinue
$r = RunApp $exe "--license"
Log "  --license: $($r.text)"
Check ($r.text -match '"activated":false') "starts out not activated"
$r = RunApp $exe "--activate BSVR-TEST-0000-0000-0001"
Log "  --activate (test-only key): $($r.text)"
Check ($r.code -ne 0 -and $r.text -match "isn't valid") "the automated-test key does NOT work in the release build"

Log "== Open the installed app (activation screen)"
$p = Start-Process -FilePath $exe -PassThru
Start-Sleep -Seconds 4
Shot "win-6-installed.png"
Check (-not $p.HasExited) "installed app opens"
if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force }
Start-Sleep -Seconds 1

Log "== Install again over the top (update)"
$p = Start-Process -FilePath $setupPath -ArgumentList "/S" -Wait -PassThru
Check ($p.ExitCode -eq 0 -and (Test-Path $exe)) "reinstalling over an existing copy works"

Log "== Silent uninstall"
Start-Process -FilePath (Join-Path $dir "Uninstall Banger Saver.exe") -ArgumentList "/S" -Wait | Out-Null
# The uninstaller hands over to a copy of itself; wait for it to finish.
for ($i = 0; $i -lt 60; $i++) { if (-not (Test-Path $exe) -and -not (Test-Path $uninstKey)) { break }; Start-Sleep -Milliseconds 500 }
Start-Sleep -Seconds 2
Check (-not (Test-Path $exe)) "app removed"
Check (-not (Test-Path $dir)) "install folder removed"
Check (-not (Test-Path $startMenu)) "Start menu folder removed"
Check (-not (Test-Path $desktop)) "desktop shortcut removed"
Check (-not (Test-Path $uninstKey)) "removed from Settings > Apps"
Check (-not (Test-Path $verbKey)) "right-click menu entry removed"

if ($fail -eq 0) { Log "ALL WINDOWS INSTALLER TESTS PASSED" } else { Log "SOME WINDOWS INSTALLER TESTS FAILED" }
exit $fail

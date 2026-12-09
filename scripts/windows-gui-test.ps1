# Live test of the Banger Saver window on a real Windows machine (GitHub Actions).
# Needs a TEST build (go build -tags citest), which accepts BSVR-TEST-0000-0000-0001.
# Screenshots every screen:
#   win-0a-activate.png    first launch: "Activate Banger Saver"
#   win-0b-wrong-key.png   a wrong key typed in: the error
#   win-0c-activated.png   the test key: "You're activated!"
#   win-1-home.png     then: the home screen with the drop zone
#   win-2-picker.png   Ctrl+O: the Windows file picker
#   win-3-result.png   a file dropped on Banger Saver.exe: the result screen
#   win-4-running.png  a whole project folder: the live checklist
#   win-5-list.png     ...and the results list
param(
  [string]$Exe = "dist/Banger Saver/Banger Saver.exe",
  [string]$Fixtures = "gui-fixtures"
)
$log = "windows-gui.log"
function Log($m) { Write-Host $m; Add-Content -Path $log -Value $m }
Set-Content -Path $log -Value "Banger Saver - Windows window test"

Add-Type -AssemblyName System.Windows.Forms, System.Drawing
Add-Type @"
using System; using System.Text; using System.Collections.Generic; using System.Runtime.InteropServices;
public static class Win {
  public delegate bool EnumProc(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc f, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  public static string[] Titles(int pid) {
    var list = new List<string>();
    EnumWindows(delegate(IntPtr h, IntPtr l) {
      uint p; GetWindowThreadProcessId(h, out p);
      if (p == (uint)pid && IsWindowVisible(h)) { var sb = new StringBuilder(512); GetWindowText(h, sb, 512); list.Add(sb.ToString()); }
      return true; }, IntPtr.Zero);
    return list.ToArray();
  }
  public static IntPtr Find(int pid, string title) {
    IntPtr found = IntPtr.Zero;
    EnumWindows(delegate(IntPtr h, IntPtr l) {
      uint p; GetWindowThreadProcessId(h, out p);
      var sb = new StringBuilder(512); GetWindowText(h, sb, 512);
      if (p == (uint)pid && IsWindowVisible(h) && sb.ToString() == title) { found = h; return false; }
      return true; }, IntPtr.Zero);
    return found;
  }
}
"@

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

function WaitTitle($p, $pattern, $seconds) {
  for ($i = 0; $i -lt $seconds * 4; $i++) {
    Start-Sleep -Milliseconds 250
    if ($p.HasExited) { return $null }
    $t = [Win]::Titles($p.Id)
    if ($t -match $pattern) { return $t }
  }
  return [Win]::Titles($p.Id)
}

function Front($p) {
  $h = [Win]::Find($p.Id, "Banger Saver")
  if ($h -ne [IntPtr]::Zero) { [Win]::SetForegroundWindow($h) | Out-Null }
}

$exePath = (Resolve-Path $Exe).Path
$fail = 0

# A fresh, not-yet-activated computer
$env:BANGERSAVER_LICENSE_DIR = Join-Path $PWD "license-gui"
Remove-Item -Recurse -Force $env:BANGERSAVER_LICENSE_DIR -ErrorAction SilentlyContinue
$licFile = Join-Path $env:BANGERSAVER_LICENSE_DIR "license.key"

# 0. First launch -> activation screen
$p = Start-Process -FilePath $exePath -PassThru
$t = WaitTitle $p "^Banger Saver$" 20
Start-Sleep -Seconds 2
Shot "win-0a-activate.png"
if ($t -match "^Banger Saver$") { Log "PASS: double-click opens the Banger Saver window" } else { Log "FAIL: no Banger Saver window ($t)"; $fail = 1 }

Front $p
Start-Sleep -Milliseconds 700
[System.Windows.Forms.SendKeys]::SendWait("bsvr-zzzz-zzzz-zzzz-zzzz{ENTER}")
Start-Sleep -Milliseconds 1200
Shot "win-0b-wrong-key.png"
if (Test-Path $licFile) { Log "FAIL: a wrong key activated Banger Saver"; $fail = 1 } else { Log "PASS: a wrong key is refused" }

# The wrong key is left selected, so typing replaces it.
[System.Windows.Forms.SendKeys]::SendWait("BSVR-TEST-0000-0000-0001{ENTER}")
for ($i = 0; $i -lt 20; $i++) { if (Test-Path $licFile) { break }; Start-Sleep -Milliseconds 250 }
Start-Sleep -Milliseconds 800
Shot "win-0c-activated.png"
if (Test-Path $licFile) { Log "PASS: typing the key and pressing Enter activates Banger Saver" } else { Log "FAIL: the key box didn't activate"; $fail = 1 }

# 1. Enter -> home screen
[System.Windows.Forms.SendKeys]::SendWait("{ENTER}")
Start-Sleep -Milliseconds 1500
Shot "win-1-home.png"

# 2. Ctrl+O -> the Windows file picker
Front $p
Start-Sleep -Milliseconds 700
[System.Windows.Forms.SendKeys]::SendWait("^o")
$t = WaitTitle $p "pick the Ableton Live Set" 10
Start-Sleep -Seconds 1
Shot "win-2-picker.png"
if ($t -match "pick the Ableton Live Set") { Log "PASS: Ctrl+O / Choose File opens the file picker" } else { Log "FAIL: the file picker did not open ($t)"; $fail = 1 }
[System.Windows.Forms.SendKeys]::SendWait("{ESC}")
Start-Sleep -Seconds 1
if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force }
Start-Sleep -Seconds 1

# 3. A file dropped on Banger Saver.exe (Windows passes it as an argument)
$song = (Resolve-Path (Join-Path $Fixtures "Drop Test/Song.als")).Path
$fixed = Join-Path (Split-Path $song) "Song_fixed.als"
$p = Start-Process -FilePath $exePath -ArgumentList "`"$song`"" -PassThru
for ($i = 0; $i -lt 120; $i++) { if (Test-Path $fixed) { break }; Start-Sleep -Milliseconds 250 }
Start-Sleep -Seconds 4
Shot "win-3-result.png"
if (Test-Path $fixed) { Log "PASS: the window fixed Song.als (Song_fixed.als created)" } else { Log "FAIL: Song_fixed.als was not created"; $fail = 1 }
if (-not $p.HasExited) { Log "PASS: the window stays open on the result"; Stop-Process -Id $p.Id -Force } else { Log "FAIL: the window closed by itself"; $fail = 1 }
Start-Sleep -Seconds 1

# 4. A whole folder of files: live checklist, then the results list
$broken = (Resolve-Path (Join-Path $Fixtures "Broken")).Path
$p = Start-Process -FilePath $exePath -ArgumentList "`"$broken`"" -PassThru
Start-Sleep -Milliseconds 1700
Shot "win-4-running.png"
$dup = Join-Path $broken "Dup Track_fixed.als"
for ($i = 0; $i -lt 120; $i++) { if (Test-Path $dup) { break }; Start-Sleep -Milliseconds 250 }
Start-Sleep -Seconds 8
Shot "win-5-list.png"
if (Test-Path $dup) { Log "PASS: checking a whole folder works (Dup Track_fixed.als created)" } else { Log "FAIL: folder check didn't fix Dup Track.als"; $fail = 1 }
if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force }

if ($fail -eq 0) { Log "ALL WINDOWS WINDOW TESTS PASSED" } else { Log "SOME WINDOWS WINDOW TESTS FAILED" }
exit $fail

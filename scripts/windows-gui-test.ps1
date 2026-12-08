# Live test on a real Windows machine (GitHub Actions).
#  1. Double-click: start Banger Saver.exe with no file and check that the
#     Windows file picker opens. Screenshot.
#  2. Drag-and-drop: start it with a file in a real console window, check the
#     fixed file appears. Screenshot of the console.
param(
  [string]$Exe = "dist/Banger Saver/Banger Saver.exe",
  [string]$Fixtures = "fixtures"
)
$log = "windows-gui.log"
function Log($m) { Write-Host $m; Add-Content -Path $log -Value $m }
Set-Content -Path $log -Value "Banger Saver - Windows live test"

Add-Type -AssemblyName System.Windows.Forms, System.Drawing
Add-Type @"
using System; using System.Text; using System.Collections.Generic; using System.Runtime.InteropServices;
public static class Win {
  public delegate bool EnumProc(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc f, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  public static string[] Titles(int pid) {
    var list = new List<string>();
    EnumWindows(delegate(IntPtr h, IntPtr l) {
      uint p; GetWindowThreadProcessId(h, out p);
      if (p == (uint)pid && IsWindowVisible(h)) { var sb = new StringBuilder(512); GetWindowText(h, sb, 512); list.Add(sb.ToString()); }
      return true; }, IntPtr.Zero);
    return list.ToArray();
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

$exePath = (Resolve-Path $Exe).Path
$fail = 0

# 1. Double-click
$p = Start-Process -FilePath $exePath -PassThru
$titles = @()
for ($i = 0; $i -lt 30; $i++) {
  Start-Sleep -Milliseconds 500
  if ($p.HasExited) { break }
  $titles = [Win]::Titles($p.Id)
  if ($titles -match "pick the Ableton Live Set") { break }
}
Start-Sleep -Seconds 2
Shot "windows-double-click.png"
Log ("windows opened by Banger Saver: " + ($titles -join " | "))
if ($titles -match "pick the Ableton Live Set") { Log "PASS: double-click opens the Windows file picker" }
else { Log "FAIL: the file picker did not open (exited: $($p.HasExited))"; $fail = 1 }
if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force }
Start-Sleep -Seconds 1

# 2. Drag-and-drop (Windows passes the dropped file as an argument)
$song = (Resolve-Path (Join-Path $Fixtures "Drop Test/Song.als")).Path
$fixed = Join-Path (Split-Path $song) "Song_fixed.als"
Remove-Item $fixed -ErrorAction SilentlyContinue
$p = Start-Process -FilePath $exePath -ArgumentList "`"$song`"" -PassThru
for ($i = 0; $i -lt 60; $i++) { if (Test-Path $fixed) { break }; Start-Sleep -Milliseconds 500 }
Start-Sleep -Seconds 3
Shot "windows-drop-run.png"
if (Test-Path $fixed) { Log "PASS: dropping Song.als on Banger Saver.exe created Song_fixed.als" }
else { Log "FAIL: Song_fixed.als was not created"; $fail = 1 }
if (-not $p.HasExited) { Log "PASS: window stays open at the end so you can read it"; Stop-Process -Id $p.Id -Force }
else { Log "FAIL: window closed by itself"; $fail = 1 }

if ($fail -eq 0) { Log "ALL WINDOWS LIVE TESTS PASSED" } else { Log "SOME WINDOWS LIVE TESTS FAILED" }
exit $fail

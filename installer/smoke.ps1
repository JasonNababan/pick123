# Installs the app on a clean Windows machine and sorts photos with real key presses.
$ErrorActionPreference = "Stop"
$photos = "$env:TEMP\Test photos"
New-Item -ItemType Directory -Force $photos | Out-Null
Copy-Item docs\screenshot.png "$photos\a.png"
Copy-Item docs\lightmap.png "$photos\b.png"
Copy-Item docs\screenshot.png "$photos\c.png"
Copy-Item docs\lightmap.png "$photos\d.png"

Start-Process build\bin\Pick123-Setup.exe /S -Wait
$exe = "$env:LOCALAPPDATA\Programs\Pick123\Pick123.exe"
if (!(Test-Path $exe)) { throw "not installed" }
if (!(Test-Path "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Pick123.lnk")) { throw "no Start menu shortcut" }

Add-Type -AssemblyName System.Windows.Forms, System.Drawing
function Shot($name) {
  $b = [Windows.Forms.Screen]::PrimaryScreen.Bounds
  $i = New-Object Drawing.Bitmap $b.Width, $b.Height
  [Drawing.Graphics]::FromImage($i).CopyFromScreen(0, 0, 0, 0, $i.Size)
  $i.Save("$PWD\shots\$name.png")
}
New-Item -ItemType Directory -Force shots | Out-Null
$app = Start-Process $exe "`"$photos`"" -PassThru
Start-Sleep 12
$shell = New-Object -ComObject WScript.Shell
$shell.AppActivate($app.Id) | Out-Null
Shot "1-help"
foreach ($k in "{ENTER}", "1", "2", "3") { [Windows.Forms.SendKeys]::SendWait($k); Start-Sleep -Milliseconds 900 }
Shot "2-sort"
[Windows.Forms.SendKeys]::SendWait("{ENTER}"); Start-Sleep 1; Shot "3-ask"
[Windows.Forms.SendKeys]::SendWait("{ENTER}"); Start-Sleep 2; Shot "4-done"
Get-ChildItem $photos -Recurse | ForEach-Object FullName
if ($app.HasExited) { throw "the app closed by itself" }
Stop-Process $app
foreach ($f in "Good\a.png", "Maybe\b.png", "Bad\c.png", "d.png") { if (!(Test-Path "$photos\$f")) { throw "missing $f" } }

# Second round: open the app empty and drop the folder into the window.
$env:DROP = $photos
$source = Start-Process powershell "-STA -File installer\dragsource.ps1" -PassThru
$app = Start-Process $exe -PassThru
Start-Sleep 8
$shell.AppActivate($app.Id) | Out-Null
[Windows.Forms.SendKeys]::SendWait("{ENTER}"); Start-Sleep 1; Shot "5-start"
Add-Type -Namespace W -Name Mouse -MemberDefinition '[DllImport("user32.dll")] public static extern void mouse_event(uint f, int x, int y, uint d, UIntPtr e);'
function MouseTo($x, $y) { [Windows.Forms.Cursor]::Position = New-Object Drawing.Point $x, $y; [W.Mouse]::mouse_event(1, 0, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 120 }
MouseTo 60 60; [W.Mouse]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 300
foreach ($i in 1..12) { MouseTo (60 + 35 * $i) (60 + 25 * $i) }
Shot "6-drag"
[W.Mouse]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero); Start-Sleep 3
$shell.AppActivate($app.Id) | Out-Null
Shot "7-dropped"
foreach ($k in "1", "{ENTER}", "{ENTER}") { [Windows.Forms.SendKeys]::SendWait($k); Start-Sleep 1 }
Stop-Process $app, $source
if (!(Test-Path "$photos\Good\d.png")) { throw "dropping a folder did not work" }

Start-Process "$env:LOCALAPPDATA\Programs\Pick123\Uninstall.exe" "/S" -Wait
Start-Sleep 4
if (Test-Path $exe) { throw "still there after uninstall" }
"All good."

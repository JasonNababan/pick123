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

Start-Process "$env:LOCALAPPDATA\Programs\Pick123\Uninstall.exe" "/S" -Wait
Start-Sleep 4
if (Test-Path $exe) { throw "still there after uninstall" }
"All good."

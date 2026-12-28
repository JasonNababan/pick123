# A small window for the test: dragging from it is like dragging a folder from Explorer.
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$f = New-Object Windows.Forms.Form
$f.FormBorderStyle = "None"; $f.StartPosition = "Manual"; $f.TopMost = $true; $f.BackColor = "Orange"
$f.Location = New-Object Drawing.Point 0, 0
$f.Size = New-Object Drawing.Size 120, 120
$f.Add_MouseDown({ $f.DoDragDrop((New-Object Windows.Forms.DataObject "FileDrop", ([string[]]@($env:DROP))), "Copy") })
[Windows.Forms.Application]::Run($f)

param(
    [Parameter(Mandatory = $true)][string]$Name,
    [string]$Serial = ''
)
if (-not $Serial) {
    . "$PSScriptRoot\device.ps1"
    $Serial = $script:UgbSerial
}
$dir = 'C:\Users\17786\Test\.shots\uidump'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
adb -s $Serial shell uiautomator dump /sdcard/uidump.xml | Out-Null
adb -s $Serial pull /sdcard/uidump.xml "$dir\$Name.xml" | Out-Null
Write-Host ("saved: " + (Join-Path $dir "$Name.xml"))

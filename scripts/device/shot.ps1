param(
    [Parameter(Mandatory=$true)][string]$Name,
    [string]$Dir = 'baseline',
    [string]$Serial = '192.168.1.70:41125'
)
$outDir = "C:\Users\17786\Test\.shots\$Dir"
New-Item -ItemType Directory -Force -Path $outDir | Out-Null
$remote = '/sdcard/ugb_shot.png'
adb -s $Serial shell screencap -p $remote | Out-Null
adb -s $Serial pull $remote "$outDir\$Name.png" | Out-Null
$f = Get-Item "$outDir\$Name.png"
Write-Host ("saved: " + $f.FullName + "  " + [math]::Round($f.Length/1KB,1) + "KB")

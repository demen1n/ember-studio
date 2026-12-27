# Checks the Windows installer: an update finds the folder of the program, and
# the uninstaller leaves the files of others alone. Needs an administrator and
# a machine to spare: see .github/workflows/installer.yml.
$ErrorActionPreference = 'Stop'

$setup = (Get-ChildItem build/bin/*-installer.exe | Select-Object -First 1).FullName
$dir = 'C:\shared tools'
$exe = "$dir\ember-studio.exe"
$own = 'ember-studio.exe', 'LICENSE', 'THIRD_PARTY_NOTICES.txt', 'uninstall.exe'

function Check($ok, $what) {
    if (-not $ok) { throw "FAILED: $what" }
    Write-Host "ok: $what"
}

function Install($arguments) {
    $p = Start-Process $setup -ArgumentList $arguments -Wait -PassThru
    Check ($p.ExitCode -eq 0) "install $arguments"
}

# The uninstaller goes on in a copy of itself: wait for what it does last.
function Uninstall($from, $done) {
    Start-Process "$from\uninstall.exe" -ArgumentList '/S' -Wait
    for ($i = 0; $i -lt 60 -and -not (& $done); $i++) { Start-Sleep -Milliseconds 500 }
    Start-Sleep -Seconds 1
}

New-Item -ItemType Directory "$dir\sub" | Out-Null
Set-Content "$dir\mine.txt" 'mine'
Set-Content "$dir\sub\mine.txt" 'mine'

Install "/S /D=$dir"
foreach ($f in $own) { Check (Test-Path "$dir\$f") "$f is installed" }

# An update without a folder goes to the same place.
Remove-Item "$dir\LICENSE"
Install '/S'
Check (Test-Path "$dir\LICENSE") 'the update went to the folder of the program'
Check (-not (Test-Path "$env:ProgramFiles\Ember Studio")) 'there is no second copy'

# A running program stops the uninstaller before it removes anything.
$lock = [IO.File]::Open($exe, 'Open', 'Read', 'Read')
Uninstall $dir { Start-Sleep -Seconds 5; $true }
$lock.Close()
Check (Test-Path $exe) 'a program in use stays'
Check (Test-Path "$dir\LICENSE") 'and so do its files'
Check (Test-Path "$dir\uninstall.exe") 'and its uninstaller'

Uninstall $dir { -not (Test-Path "$dir\uninstall.exe") }
foreach ($f in $own) { Check (-not (Test-Path "$dir\$f")) "$f is removed" }
Check (Test-Path "$dir\mine.txt") 'a file of the user stays'
Check (Test-Path "$dir\sub\mine.txt") 'a folder of the user stays'

# The default folder has nothing else: it goes too.
Install '/S'
$default = "$env:ProgramFiles\Ember Studio\Ember Studio"
Check (Test-Path "$default\ember-studio.exe") 'after a removal the default folder is offered'
Uninstall $default { -not (Test-Path "$env:ProgramFiles\Ember Studio") }
Check (-not (Test-Path "$env:ProgramFiles\Ember Studio")) 'an empty folder is removed'

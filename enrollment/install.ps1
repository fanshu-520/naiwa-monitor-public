param([Parameter(Mandatory=$true)][string]$Code)
$ErrorActionPreference='Stop'
if(-not ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Use an administrator PowerShell window'}
$arch=[Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE','Machine')
switch($arch){'AMD64'{$sum='@windows-amd64@'}'ARM64'{$sum='@windows-arm64@'}default{throw 'Windows amd64/arm64 only'}}
$dir=Join-Path $env:ProgramFiles 'NaiwaMonitor'
if((Test-Path -LiteralPath $dir) -or (Get-Service -Name NaiwaMonitor -ErrorAction SilentlyContinue)){throw 'NaiwaMonitor already exists. Nothing changed.'}
$bin=Join-Path $dir 'agent.exe'
$key=Join-Path $dir 'node.key'
$work=New-TemporaryFile
try{
 Invoke-WebRequest -UseBasicParsing -MaximumRedirection 0 -Uri ('https://monitor.example.com/probe/files/windows-'+$arch.ToLowerInvariant()) -OutFile $work.FullName
 if((Get-FileHash -Algorithm SHA256 -LiteralPath $work.FullName).Hash -ne $sum){throw 'Agent checksum mismatch'}
 New-Item -ItemType Directory -Path $dir | Out-Null
 & icacls.exe $dir /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-19:(OI)(CI)RX' | Out-Null
 if($LASTEXITCODE){throw 'Could not protect service directory'}
 Copy-Item -LiteralPath $work.FullName -Destination $bin
 if((Get-FileHash -Algorithm SHA256 -LiteralPath $bin).Hash -ne $sum){throw 'Agent checksum mismatch'}
 $Code | & $bin enroll $key
 if($LASTEXITCODE){throw 'Pairing failed'}
 $command='"'+$bin+'" service "'+$key+'"'
 New-Service -Name NaiwaMonitor -BinaryPathName $command -DisplayName 'Naiwa Monitor' -StartupType Automatic | Out-Null
 & sc.exe config NaiwaMonitor obj= 'NT AUTHORITY\LocalService'
 if($LASTEXITCODE){throw 'Service account not configured'}
 & sc.exe failure NaiwaMonitor reset= 86400 actions= restart/15000/restart/30000/restart/60000
 if($LASTEXITCODE){throw 'Recovery policy failed'}
 Start-Service -Name NaiwaMonitor
 Get-Service -Name NaiwaMonitor
}finally{Remove-Item -LiteralPath $work.FullName -Force}

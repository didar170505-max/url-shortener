$ErrorActionPreference = "Stop"

$projectRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $projectRoot

# Ensure Go is available for this session.
$goBin = "C:\Program Files\Go\bin"
if ($env:Path -notlike "*$goBin*") {
  $env:Path += ";$goBin"
}

Write-Host "Starting API on http://localhost:8080 ..."
go run .\cmd\api


@echo off
chcp 65001 >nul
REM Build GameLog.exe. Requires Go 1.24 or newer: https://go.dev/dl/
cd /d %~dp0
go vet . || exit /b 1
go build -trimpath -ldflags "-H windowsgui -s -w" -o GameLog.exe .
if errorlevel 1 exit /b 1
echo Done: GameLog.exe
echo Try the interface with sample data: GameLog.exe --demo

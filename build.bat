@echo off
chcp 65001 >nul
REM Build GameLog. Requires Go 1.24 or newer: https://go.dev/dl/
REM   build.bat         personal build: GameLog.exe (data in %LOCALAPPDATA%\GameLog)
REM   build.bat share   shared build (the one in Releases): GuiBanBe\GameLog.exe
REM                     asks for the Steam folder on first run, keeps its data in GameLog-data next to the exe
cd /d %~dp0
REM the stamp lets a later build of the same version replace an earlier one; it is not shown in the app
for /f %%i in ('powershell -NoProfile -Command "(Get-Date).ToUniversalTime().ToString('yyyyMMddHHmmss')"') do set STAMP=%%i
set LD=-H windowsgui -s -w -X main.buildMarker=GAMELOG_BUILD=%STAMP%;
go vet . || exit /b 1
if /i "%~1"=="share" (
  if not exist GuiBanBe mkdir GuiBanBe
  go build -trimpath -ldflags "%LD% -X main.edition=share" -o GuiBanBe\GameLog.exe .
  if errorlevel 1 exit /b 1
  echo Done: GuiBanBe\GameLog.exe
  exit /b 0
)
go build -trimpath -ldflags "%LD%" -o GameLog.exe .
if errorlevel 1 exit /b 1
echo Done: GameLog.exe
echo Try the interface with sample data: GameLog.exe --demo

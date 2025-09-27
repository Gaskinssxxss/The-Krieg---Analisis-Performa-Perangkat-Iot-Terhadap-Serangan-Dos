@echo off
REM ==========================================
REM Super-simple builder (tanpa blok ())
REM ==========================================

REM --- EDIT: root project folder ---
set ROOT=C:\Users\User\Desktop\ddosprojt\dos

REM --- cek Go ---
where go >nul 2>&1
IF ERRORLEVEL 1 (
  echo [ERROR] Go tidak ditemukan di PATH. Install Go 1.21+ dan buka terminal baru.
  goto :eof
)

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

echo [INFO] ROOT=%ROOT%
echo [INFO] GOOS=%GOOS% GOARCH=%GOARCH% CGO_ENABLED=%CGO_ENABLED%
echo.

call :BUILD pcap-agg-go pcap-agg.exe
call :BUILD collector-go collector.exe
call :BUILD logger-go logger.exe

IF EXIST "%ROOT%\apps\echo-go\go.mod" call :BUILD echo-go echo.exe

echo.
echo [OK] Build selesai.
goto :eof


:BUILD
set APP=%1
set OUT=%2
set APPDIR=%ROOT%\apps\%APP%

IF NOT EXIST "%APPDIR%" echo [SKIP] %APP% tidak ada & goto :eof
IF NOT EXIST "%APPDIR%\go.mod" echo [WARN] %APP% tanpa go.mod (lewati) & goto :eof

echo [BUILD] %APP%  ->  %OUT%
pushd "%APPDIR%" >nul

go mod tidy
IF ERRORLEVEL 1 echo   [ERROR] go mod tidy gagal untuk %APP% & popd >nul & goto :eof

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w" -o "%OUT%"
IF ERRORLEVEL 1 echo   [ERROR] go build gagal untuk %APP% & popd >nul & goto :eof

echo   [OK] %OUT% dibuat
popd >nul
goto :eof

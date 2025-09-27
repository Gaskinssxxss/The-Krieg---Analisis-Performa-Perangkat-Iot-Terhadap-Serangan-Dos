@echo off
setlocal ENABLEEXTENSIONS

REM ==== Konfigurasi path (EDIT sesuai lokasi kamu) ====
set "ROOT=C:\Users\User\Desktop\ddosprojt\dos"
set "GO_BIN=%ROOT%\apps"
set "NODE_BIN=%ROOT%\apps"

REM ==== Pastikan .env ada di ROOT ====
if not exist "%ROOT%\.env" (
  echo [ERROR] .env tidak ditemukan di %ROOT%
  exit /b 1
)

REM ==== Muat SEMUA variabel dari .env ====
call "%ROOT%\scripts\env_load.bat" "%ROOT%\.env"
if errorlevel 1 (
  echo [ERROR] Gagal memuat environment dari .env
  exit /b 1
)

REM ==== Ambil RUN_ID untuk penamaan log ====
if "%RUN_ID%"=="" (
  echo [ERROR] RUN_ID belum diisi di .env
  exit /b 1
)
echo [INFO] RUN_ID=%RUN_ID%

REM ==== Siapkan folder log ====
set "LOG_DIR=%ROOT%\runs\logs\%RUN_ID%"
if not exist "%LOG_DIR%" mkdir "%LOG_DIR%"

call :LOGHEADER "%LOG_DIR%\collector-go.log" "collector-go"
call :LOGHEADER "%LOG_DIR%\pcap-agg-go.log"  "pcap-agg-go"
call :LOGHEADER "%LOG_DIR%\logger-go.log"    "logger-go"
call :LOGHEADER "%LOG_DIR%\echo-node.log"    "echo-node"
call :LOGHEADER "%LOG_DIR%\loadgen-node.log" "loadgen-node"

echo [1/4] Start collector-go (CPU/RAM mosquitto)...
start "collector-go" cmd /c ^
  cd /d "%GO_BIN%\collector-go" ^&^& ^
  collector.exe >> "%LOG_DIR%\collector-go.log" 2>&1

echo [2/4] Start pcap-agg-go (ADMIN required)...
start "pcap-agg-go" cmd /c ^
  cd /d "%GO_BIN%\pcap-agg-go" ^&^& ^
  pcap-agg.exe >> "%LOG_DIR%\pcap-agg-go.log" 2>&1

echo [3/4] Start logger-go (MQTT -> Mongo)...
start "logger-go" cmd /c ^
  cd /d "%GO_BIN%\logger-go" ^&^& ^
  logger.exe >> "%LOG_DIR%\logger-go.log" 2>&1

echo [4/4] Start echo responder (optional, Node)...
if exist "%NODE_BIN%\echo-node\package.json" (
  start "echo-node" cmd /c ^
    cd /d "%NODE_BIN%\echo-node" ^&^& ^
    npm start >> "%LOG_DIR%\echo-node.log" 2>&1
) else (
  echo [INFO] echo-node tidak ditemukan, lewati.
)

REM ==== LOADGEN DINONAKTIFKAN ====
echo [INFO] loadgen-node TIDAK dijalankan otomatis pada skrip ini.
echo        Jika ingin menyalakan manual:
echo        1) cd /d "%NODE_BIN%\loadgen-node"
echo        2) npm start    ^(atau: node index.js --clients 50 --rate 10 ...^)
echo        Log: "%LOG_DIR%\loadgen-node.log"
echo.

echo [OK] Komponen aktif tanpa loadgen. Cek log di:
echo   %LOG_DIR%\collector-go.log
echo   %LOG_DIR%\pcap-agg-go.log
echo   %LOG_DIR%\logger-go.log
echo   %LOG_DIR%\echo-node.log
echo   %LOG_DIR%\loadgen-node.log  ^(kosong bila belum dijalankan manual^)
echo.
echo Tips: notepad "%LOG_DIR%\pcap-agg-go.log"
echo.
endlocal
goto :eof

:LOGHEADER
set "F=%~1"
set "NAME=%~2"
echo ==== %NAME% (RUN_ID=%RUN_ID%) ====>> "%F%"
echo started at %date% %time%>> "%F%"
echo.>> "%F%"
goto :eof

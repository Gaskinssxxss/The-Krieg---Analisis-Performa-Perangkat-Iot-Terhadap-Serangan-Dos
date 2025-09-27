@echo off
setlocal
set "ROOT=C:\Users\User\Desktop\ddosprojt\dos"
if "%~1"=="" (
  echo Pemakaian: open_logs.bat RUN_ID
  echo   contoh: open_logs.bat 2025-09-25T13-30_baseline_qos0_1rps
  exit /b 1
)
set "LOG_DIR=%ROOT%\runs\logs\%~1"
if not exist "%LOG_DIR%" (
  echo [ERROR] Folder log tidak ditemukan: %LOG_DIR%
  exit /b 1
)
start notepad "%LOG_DIR%\collector-go.log"
start notepad "%LOG_DIR%\pcap-agg-go.log"
start notepad "%LOG_DIR%\logger-go.log"
start notepad "%LOG_DIR%\echo-node.log"
start notepad "%LOG_DIR%\loadgen-node.log"
endlocal

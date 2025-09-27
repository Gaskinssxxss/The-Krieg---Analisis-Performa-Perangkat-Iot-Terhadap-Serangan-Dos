@echo off
setlocal
set ROOT=C:\Users\User\Desktop\ddosprojt\dos

for %%D in (pcap-agg-go collector-go logger-go echo-go) do (
  if exist "%ROOT%\apps\%%D\*.exe" (
    del /q "%ROOT%\apps\%%D\*.exe"
    echo [CLEAN] %ROOT%\apps\%%D\*.exe
  )
)
echo [OK] Clean selesai.
endlocal

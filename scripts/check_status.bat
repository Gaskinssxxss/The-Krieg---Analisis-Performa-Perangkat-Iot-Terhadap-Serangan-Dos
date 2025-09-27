@echo off
echo [STATUS] Proses terkait:
for %%P in (collector.exe pcap-agg.exe logger.exe echo.exe node.exe) do (
  tasklist /fi "imagename eq %%P" | find /i "%%P" >nul && (
    echo   - %%P : RUNNING
  ) || (
    echo   - %%P : (not running)
  )
)
echo.
echo [LOG DIR] runs\logs\%RUN_ID%  (sesuaikan RUN_ID saat ini)

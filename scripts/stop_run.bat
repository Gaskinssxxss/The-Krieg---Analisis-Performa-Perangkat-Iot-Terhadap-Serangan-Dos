@echo off
echo [STOP] Menghentikan proses komponen...

REM hentikan Node apps
taskkill /im node.exe /f >nul 2>&1

REM hentikan Go apps (nama exe default dari build kita)
taskkill /im collector.exe /f >nul 2>&1
taskkill /im pcap-agg.exe /f >nul 2>&1
taskkill /im logger.exe /f >nul 2>&1
taskkill /im echo.exe /f >nul 2>&1

echo [OK] Stop sequence selesai.

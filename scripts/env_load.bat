@echo off
REM Usage: call scripts\env_load.bat "C:\path\to\.env"

if "%~1"=="" (
  echo [env_load] ERROR: path .env tidak diberikan
  exit /b 1
)

set "_ENV_FILE=%~1"
if not exist "%_ENV_FILE%" (
  echo [env_load] ERROR: file tidak ditemukan: %_ENV_FILE%
  exit /b 1
)

REM Baca baris-baris non-komentar (#) dan parse KEY=VALUE.
REM "tokens=1,* delims==" memastikan VALUE boleh berisi tanda '=' tambahan.
for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%_ENV_FILE%") do (
  if not "%%~A"=="" (
    set "%%~A=%%~B"
  )
)

exit /b 0

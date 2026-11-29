@echo off
rem MinIO Yu quick menu: double-click to open the menu.
rem Arguments are passed to yu.ps1 unchanged, e.g.  yu.bat -Run BuildExe
rem Service actions ask for administrator rights by themselves (UAC).
setlocal
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0yu.ps1" %*
set "YU_EXIT=%ERRORLEVEL%"
if not "%YU_EXIT%"=="0" if "%~1"=="" (
  echo.
  echo yu.ps1 exited with code %YU_EXIT%. Logs: %~dp0logs
  pause
)
endlocal & exit /b %YU_EXIT%

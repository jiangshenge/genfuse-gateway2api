@echo off
setlocal
title GenFuse Gateway Installer
if not defined LOCALAPPDATA goto failed
if not exist "%~dp0unified-gateway.exe" goto missing
if not exist "%~dp0Start-GenFuse.cmd" goto missing
set "destination=%LOCALAPPDATA%\GenFuseGateway"
if not exist "%destination%\." (
  mkdir "%destination%" || goto failed
)
copy /y "%~dp0unified-gateway.exe" "%destination%\unified-gateway.exe" >nul
if errorlevel 1 goto failed
copy /y "%~dp0Start-GenFuse.cmd" "%destination%\Start-GenFuse.cmd" >nul
if errorlevel 1 goto failed
echo Installed: "%destination%"
echo Next time, open that folder and run Start-GenFuse.cmd.
"%destination%\unified-gateway.exe" --web
if errorlevel 1 goto failed
exit /b 0

:missing
echo Extract all files from the Windows ZIP before running this installer.
pause
exit /b 2

:failed
echo Installation or startup failed. Close any running GenFuse window and try again.
pause
exit /b 1

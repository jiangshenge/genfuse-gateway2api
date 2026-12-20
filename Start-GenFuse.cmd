@echo off
setlocal
title GenFuse Gateway
if not exist "%~dp0unified-gateway.exe" (
  echo unified-gateway.exe is missing. Extract all files from the ZIP into the same folder.
  pause
  exit /b 2
)
if "%~1"=="" (
  echo Opening the local web console. If it does not open, visit http://127.0.0.1:8787/
  "%~dp0unified-gateway.exe" --web
) else (
  "%~dp0unified-gateway.exe" %*
)
set "code=%errorlevel%"
if not "%code%"=="0" (
  echo.
  echo GenFuse Gateway exited with code %code%.
  echo If the program could not start, share the error text, without your API keys.
  pause
)
exit /b %code%

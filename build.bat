@echo off
REM DOCFORGE Build Script for Windows

echo ========================================
echo Building DOCFORGE...
echo ========================================
echo.

REM Check if Go is installed
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo [ERROR] Go is not installed or not in PATH
    echo.
    echo Please install Go from: https://go.dev/dl/
    echo.
    pause
    exit /b 1
)

echo [1/3] Checking Go version...
go version
echo.

echo [2/3] Downloading dependencies...
go mod download
if %ERRORLEVEL% NEQ 0 (
    echo [ERROR] Failed to download dependencies
    pause
    exit /b 1
)
echo.

echo [3/3] Building binary...
go build -o forge.exe main.go
if %ERRORLEVEL% NEQ 0 (
    echo [ERROR] Build failed
    pause
    exit /b 1
)
echo.

echo ========================================
echo Build successful!
echo ========================================
echo.
echo Binary created: forge.exe
echo.
echo Quick start:
echo   forge.exe init
echo   forge.exe scan
echo   forge.exe docs
echo.
echo For rage mode:
echo   forge.exe docs --rage
echo.

pause

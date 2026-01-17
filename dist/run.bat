@echo off
setlocal enabledelayedexpansion

:: DOCFORGE Runner - No installation required
:: Double-click this file to generate documentation

color 0A
title DOCFORGE - Documentation Generator

echo.
echo ============================================
echo   DOCFORGE - Documentation from Real Code
echo ============================================
echo.

:: Check if forge.exe exists
if not exist "%~dp0forge.exe" (
    echo [ERROR] forge.exe not found in this folder.
    echo Please ensure forge.exe is in the same folder as this script.
    echo.
    pause
    exit /b 1
)

:: Prompt for project path
echo Step 1: Select Project
echo -----------------------
echo.
echo Enter the full path to the project you want to document.
echo (You can drag and drop the folder here, or paste the path)
echo.
echo Example: C:\Users\YourName\Projects\MyApp
echo.
set /p PROJECT_PATH="Project path: "

:: Remove quotes if user added them
set PROJECT_PATH=%PROJECT_PATH:"=%

:: Validate path
if not exist "%PROJECT_PATH%" (
    echo.
    echo [ERROR] Path not found: %PROJECT_PATH%
    echo Please check the path and try again.
    echo.
    pause
    exit /b 1
)

echo.
echo Project found: %PROJECT_PATH%
echo.

:: Prompt for mode
echo Step 2: Choose Documentation Mode
echo ----------------------------------
echo.
echo [1] Normal Mode  - Standard documentation (recommended)
echo [2] Rage Mode    - Maximum detail, exhaustive analysis
echo.
set /p MODE_CHOICE="Select mode (1 or 2): "

if "%MODE_CHOICE%"=="1" (
    set MODE_FLAG=
    set MODE_NAME=Normal
) else if "%MODE_CHOICE%"=="2" (
    set MODE_FLAG=--rage
    set MODE_NAME=Rage
) else (
    echo.
    echo [ERROR] Invalid choice. Please enter 1 or 2.
    echo.
    pause
    exit /b 1
)

echo.
echo Mode selected: %MODE_NAME%
echo.

:: Change to project directory
cd /d "%PROJECT_PATH%"

:: Step 3: Check if initialization is needed
echo Step 3: Preparing Project
echo --------------------------
echo.

if not exist "forge.config.json" (
    echo First-time setup detected. Initializing project...
    "%~dp0forge.exe" init >nul 2>&1
    if !ERRORLEVEL! NEQ 0 (
        echo [WARNING] Initialization encountered an issue. Continuing...
    )
    echo Initialization complete.
    echo.
)

:: Step 4: Scan the project (always run, silent)
echo Scanning project structure...
"%~dp0forge.exe" scan >nul 2>&1
if !ERRORLEVEL! NEQ 0 (
    echo [WARNING] Project scan encountered an issue. Continuing...
)
echo Scan complete.
echo.

:: Step 5: Generate documentation
echo Step 4: Generating Documentation
echo ---------------------------------
echo.
echo Forging documentation (%MODE_NAME% mode)...
echo.

"%~dp0forge.exe" docs %MODE_FLAG%

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ============================================
    echo   DONE ✓ Documentation generated
    echo ============================================
    echo.
    echo Location: %PROJECT_PATH%\docs\
    echo.
    echo Generated files:
    echo   - README.md
    echo   - ARCHITECTURE.md
    echo   - ENV.md (if applicable)
    echo   - ONBOARDING.md
    echo.
    echo Opening Forge UI for preview...
    start http://localhost:3000
    echo.
) else (
    echo.
    echo ============================================
    echo   Documentation generation completed
    echo ============================================
    echo.
    echo Check %PROJECT_PATH%\docs\ for results.
    echo.
)

echo Press any key to exit...
pause >nul

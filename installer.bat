@echo off
setlocal EnableDelayedExpansion
echo ===================================================
echo     Installing ggrab - The Ultimate Git Downloader
echo ===================================================
echo.

:: Check if Go is installed
where go >nul 2>nul
if %ERRORLEVEL% EQU 0 (
    echo [INFO] Go compiler detected. Building from source...
    go install
    if !ERRORLEVEL! EQU 0 (
        echo.
        echo [SUCCESS] ggrab installed successfully via Go!
        echo You can now use the "ggrab" command from any terminal.
        pause
        exit /b 0
    ) else (
        echo [ERROR] Failed to compile and install via Go.
        pause
        exit /b 1
    )
)

:: If Go is not installed, fallback to copying the pre-compiled binary if it exists
echo [WARN] Go compiler not found on this system.
echo Checking for pre-compiled binary...

if exist "ggrab.exe" (
    echo [INFO] Found ggrab.exe locally.
    
    set "INSTALL_DIR=%LOCALAPPDATA%\ggrab\bin"
    if not exist "!INSTALL_DIR!" (
        mkdir "!INSTALL_DIR!"
    )
    
    echo [INFO] Copying to !INSTALL_DIR!
    copy /y "ggrab.exe" "!INSTALL_DIR!\ggrab.exe" >nul
    
    :: Add to User PATH if not already present
    echo %PATH% | findstr /i /c:"!INSTALL_DIR!" >nul
    if !ERRORLEVEL! NEQ 0 (
        echo [INFO] Adding !INSTALL_DIR! to User PATH...
        :: Using PowerShell to safely append to User PATH without expanding system variables
        powershell -Command "[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';%LOCALAPPDATA%\ggrab\bin', 'User')"
    )
    
    echo.
    echo [SUCCESS] ggrab installed successfully!
    echo Please restart your terminal so the PATH changes take effect.
    echo You can then run "ggrab" from anywhere.
    pause
    exit /b 0
) else (
    echo [ERROR] No pre-compiled "ggrab.exe" found and Go is not installed.
    echo Please install Go from https://go.dev/dl/ or build the executable first.
    pause
    exit /b 1
)

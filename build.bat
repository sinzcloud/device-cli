@echo off
setlocal enabledelayedexpansion

set APP_NAME=device-cli
set DIST_DIR=dist

if not exist %DIST_DIR% (
    mkdir %DIST_DIR%
)

:: Get target platform from argument (default to "all" if empty)
set TARGET=%~1
if "%TARGET%"=="" (
    set TARGET=all
)

if /i "%TARGET%"=="all" goto build_all
if /i "%TARGET%"=="windows" goto build_windows
if /i "%TARGET%"=="win" goto build_windows
if /i "%TARGET%"=="linux" goto build_linux
if /i "%TARGET%"=="mac" goto build_mac
if /i "%TARGET%"=="darwin" goto build_mac
if /i "%TARGET%"=="macos" goto build_mac

echo [ERROR] Unknown platform: %TARGET%
echo Available options: all, windows (win), linux, mac (darwin)
goto end

:build_all
echo.
echo Building for all platforms...
echo.
call :compile windows amd64 .exe
call :compile windows 386 .exe
call :compile linux amd64
call :compile linux arm64
call :compile darwin amd64
call :compile darwin arm64
goto done

:build_windows
echo.
echo Building for Windows...
echo.
call :compile windows amd64 .exe
call :compile windows 386 .exe
goto done

:build_linux
echo.
echo Building for Linux...
echo.
call :compile linux amd64
call :compile linux arm64
goto done

:build_mac
echo.
echo Building for macOS...
echo.
call :compile darwin amd64
call :compile darwin arm64
goto done

:compile
:: Parameters: %1=GOOS, %2=GOARCH, %3=extension(optional)
set TEMP_OS=%1
set TEMP_ARCH=%2
set EXT=%3
echo [+] Compiling for %TEMP_OS%/%TEMP_ARCH%...
set GOOS=%TEMP_OS%
set GOARCH=%TEMP_ARCH%
go build -ldflags="-w -s" -o %DIST_DIR%/%APP_NAME%-%TEMP_OS%-%TEMP_ARCH%%EXT% main.go
if %errorlevel% neq 0 (
    echo [ERROR] Build failed for %TEMP_OS%/%TEMP_ARCH%
) else (
    echo [SUCCESS] Saved to %DIST_DIR%/%APP_NAME%-%TEMP_OS%-%TEMP_ARCH%%EXT%
)
echo.
goto :eof

:done
echo ===================================================
echo Compilation completed. Files:
dir %DIST_DIR%
echo ===================================================

:end
:: Pause only if run without parameters (e.g. double clicked in explorer)
if "%~1"=="" if not defined NOPAUSE pause

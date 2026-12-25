@echo off
rem Checks for Go 1.21+, then builds the code writer and runs its tests.
rem Usage: setup.bat [/y]     (/y installs Go without asking, if it is missing)
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin"

echo Checking for Go 1.21 or later...
call :check_go
if not errorlevel 1 goto build
if not exist ..\setup.bat goto nogo
echo Not found, or too old. Running the main setup, which can install it...
call ..\setup.bat %*
cd /d "%~dp0"
set "PATH=%ProgramFiles%\Go\bin;%PATH%"
call :check_go
if not errorlevel 1 goto build

:nogo
echo Go 1.21 or later is needed. Install it from https://go.dev/dl/ and run setup again.
goto fail

:build
go version
echo Building and testing: this compiles and runs the example programs and their tests. The first time it can take a minute or two...
go vet .
if errorlevel 1 goto fail
go test -count=1 .
if errorlevel 1 goto fail
go build -o codegen.exe .
if errorlevel 1 goto fail
echo Setup complete. Next: train.bat
if "%~1"=="" pause
exit /b 0

:fail
if "%~1"=="" pause
exit /b 1

:check_go
where go >nul 2>nul
if errorlevel 1 exit /b 1
set "GOMAJOR="
set "GOMINOR=0"
for /f "tokens=1,2 delims=." %%a in ('go env GOVERSION 2^>nul') do (
  set "GOMAJOR=%%a"
  set "GOMINOR=%%b"
)
if not defined GOMAJOR exit /b 1
if not "%GOMAJOR%"=="go1" exit /b 0
if %GOMINOR% LSS 21 exit /b 1
exit /b 0

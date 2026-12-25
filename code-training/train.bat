@echo off
rem Learns from examples\functions.go, checks that every program compiles and
rem runs and that every helper function gives the results its test lines say,
rem writes code-model.gguf, then scores the model on requests.txt and the
rem writer on new-code.txt.
rem Usage: train.bat [/nopause]
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin"
where go >nul 2>nul
if errorlevel 1 (
  echo Go not found. Run setup.bat first.
  goto fail
)
go build -o codegen.exe .
if errorlevel 1 goto fail
codegen.exe train
if errorlevel 1 goto fail
echo.
codegen.exe score
if errorlevel 1 goto fail
echo.
echo Next: run.bat "ask for a name and say hello"
echo       or start run.bat and type:  say "Hi" 3 times
echo       or:  run.bat build "find the area of a rectangle"    (writes the program and its tests, runs the tests)
echo       or:  run.bat triggers    (lists every trigger word and what it leads to)
if "%~1"=="" pause
exit /b 0

:fail
if "%~1"=="" pause
exit /b 1

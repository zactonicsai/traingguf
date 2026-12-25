@echo off
rem run.bat                             chat: describe a program, see it, test it, run it
rem run.bat "request" ["request" ...]   write one program and its test program, save both in
rem                                     the generated folder, run the tests, run the program
rem run.bat build "request" [...]       the same, but stop after the tests (nothing is typed in)
rem run.bat write "request" [...]       only print the program:  run.bat write "say hello" > hello.go
rem run.bat tests "request" [...]       only print its test program
rem run.bat words [word ...]            list the word families the model knows, or look words up
rem run.bat triggers [word ...]         list every trigger word and what it leads to, or look words up
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin"
where go >nul 2>nul
if errorlevel 1 (
  echo Go not found. Run setup.bat first. 1>&2
  exit /b 1
)
if not exist code-model.gguf (
  echo No model yet. Run train.bat first. 1>&2
  exit /b 1
)
go build -o codegen.exe .
if errorlevel 1 exit /b 1

if "%~1"=="" goto chat
if /i "%~1"=="write" goto write
if /i "%~1"=="tests" goto write
if /i "%~1"=="build" goto write
if /i "%~1"=="words" goto write
if /i "%~1"=="triggers" goto write
codegen.exe run %*
exit /b %errorlevel%

:chat
codegen.exe chat
exit /b %errorlevel%

:write
codegen.exe %*
exit /b %errorlevel%

@echo off
rem Trains the code writer, loads it into Ollama as "code-writer", and checks
rem that Ollama's answers match this program's.
rem Usage: ollama-setup.bat [/nopause]
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin;%LOCALAPPDATA%\Programs\Ollama"
set "NAME=code-writer"

where go >nul 2>nul
if errorlevel 1 (
  echo Go not found. Run setup.bat first.
  goto fail
)
where ollama >nul 2>nul
if errorlevel 1 (
  echo Ollama not found. Install it from https://ollama.com/download
  goto fail
)
ollama list >nul 2>nul
if errorlevel 1 (
  echo Ollama isn't running. Open the Ollama app and try again.
  goto fail
)

go build -o codegen.exe .
if errorlevel 1 goto fail
codegen.exe train
if errorlevel 1 goto fail
ollama create %NAME% -f Modelfile
if errorlevel 1 goto fail
codegen.exe check-ollama %NAME%
if errorlevel 1 goto fail
echo.
echo Ready. Try: ollama run %NAME% "ask for a name and say hello"
echo Ollama answers with each function as it is written. To fill blanks, as in "count to 20", to write new code, or to get the test program, use run.bat
if "%~1"=="" pause
exit /b 0

:fail
if "%~1"=="" pause
exit /b 1

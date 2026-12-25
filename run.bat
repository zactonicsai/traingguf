@echo off
rem run.bat                                   train on training.txt, then type sentences
rem run.bat train   [training.txt] [model.gguf]
rem run.bat predict "sentence"     [model.gguf]
rem run.bat score   [test.txt]     [model.gguf]     how many test sentences get the right label
rem run.bat triggers [model.gguf]                   every word the model knows and the label it leads to
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin"
where go >nul 2>nul
if errorlevel 1 (
  echo Go not found. Run setup.bat first.
  if "%~1"=="" pause
  exit /b 1
)
go build -o txt2gguf.exe .
if errorlevel 1 goto fail

if "%~1"=="" goto interactive
if /i "%~1"=="train" goto train
if /i "%~1"=="predict" goto predict
if /i "%~1"=="score" goto score
if /i "%~1"=="triggers" goto triggers
:usage
echo Usage: run.bat train [text file] [gguf file]
echo        run.bat predict "sentence" [gguf file]
echo        run.bat score [test file] [gguf file]
echo        run.bat triggers [gguf file]
exit /b 1

:triggers
set "OUT=%~2"
if not defined OUT set "OUT=model.gguf"
txt2gguf.exe triggers "%OUT%"
exit /b %errorlevel%

:score
set "IN=%~2"
set "OUT=%~3"
if not defined IN set "IN=test.txt"
if not defined OUT set "OUT=model.gguf"
txt2gguf.exe score "%OUT%" "%IN%"
exit /b %errorlevel%

:train
set "IN=%~2"
set "OUT=%~3"
if not defined IN set "IN=training.txt"
if not defined OUT set "OUT=model.gguf"
txt2gguf.exe train "%IN%" "%OUT%"
exit /b %errorlevel%

:predict
if "%~2"=="" goto usage
set "OUT=%~3"
if not defined OUT set "OUT=model.gguf"
txt2gguf.exe predict "%OUT%" "%~2"
exit /b %errorlevel%

:interactive
txt2gguf.exe train training.txt model.gguf
if errorlevel 1 goto fail
echo.
echo Type a sentence to label it. Press Enter on an empty line to quit.
:ask
set "SENTENCE="
set /p "SENTENCE=> "
if not defined SENTENCE exit /b 0
set "SENTENCE=%SENTENCE:"=%"
if not defined SENTENCE exit /b 0
txt2gguf.exe predict model.gguf "%SENTENCE%"
goto ask

:fail
if "%~1"=="" pause
exit /b 1

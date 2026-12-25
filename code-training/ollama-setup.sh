#!/usr/bin/env bash
# Trains the code writer, loads it into Ollama as "code-writer", and checks
# that Ollama's answers match this program's.
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/../.tools/go/bin:$PATH:/usr/local/go/bin"
NAME=code-writer

command -v go >/dev/null || { echo "Go not found. Run ./setup.sh first."; exit 1; }
command -v ollama >/dev/null || { echo "Ollama not found. Install it from https://ollama.com/download"; exit 1; }
ollama list >/dev/null 2>&1 || { echo "Ollama isn't running. Open the Ollama app, or run: ollama serve"; exit 1; }

go build -o codegen .
./codegen train
ollama create "$NAME" -f Modelfile
./codegen check-ollama "$NAME"
echo; echo "Ready. Try: ollama run $NAME \"ask for a name and say hello\""
echo "Ollama answers with each function as it is written. To fill blanks, as in \"count to 20\", to write new code, or to get the test program, use ./run.sh"

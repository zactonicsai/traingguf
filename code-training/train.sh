#!/usr/bin/env bash
# Learns from examples/functions.go, checks that every program compiles and
# runs and that every helper function gives the results its test lines say,
# writes code-model.gguf, then scores the model on requests.txt and the
# writer on new-code.txt.
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/../.tools/go/bin:$PATH:/usr/local/go/bin"
command -v go >/dev/null || { echo "Go not found. Run ./setup.sh first."; exit 1; }

go build -o codegen .
./codegen train
echo
./codegen score
echo; echo 'Next: ./run.sh "ask for a name and say hello"'
echo "      ./run.sh 'say \"Hi\" 3 times'"
echo "      ./run.sh build 'show \"Area:\" the area of 6 by 4'    (writes the program and its tests, runs the tests)"
echo "      ./run.sh triggers    (lists every trigger word and what it leads to)"

#!/usr/bin/env bash
# ./run.sh                             chat: describe a program, see it, test it, run it
# ./run.sh "request" ["request" ...]   write one program and its test program, save both in
#                                      the generated folder, run the tests, run the program
# ./run.sh build "request" [...]       the same, but stop after the tests (nothing is typed in)
# ./run.sh write "request" [...]       only print the program:  ./run.sh write "say hello" > hello.go
# ./run.sh tests "request" [...]       only print its test program
# ./run.sh words [word ...]            list the word families the model knows, or look words up
# ./run.sh triggers [word ...]         list every trigger word and what it leads to, or look words up
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/../.tools/go/bin:$PATH:/usr/local/go/bin"
command -v go >/dev/null || { echo "Go not found. Run ./setup.sh first." >&2; exit 1; }
[[ -f code-model.gguf ]] || { echo "No model yet. Run ./train.sh first." >&2; exit 1; }
go build -o codegen .

case "${1:-}" in
  "")    ./codegen chat ;;
  write|tests|build|words|triggers) ./codegen "$@" ;;
  *)     ./codegen run "$@" ;;
esac

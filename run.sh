#!/usr/bin/env bash
# ./run.sh                                   train on training.txt, then type sentences
# ./run.sh train   [training.txt] [model.gguf]
# ./run.sh predict "sentence"     [model.gguf]
# ./run.sh score   [test.txt]     [model.gguf]     how many test sentences get the right label
# ./run.sh triggers [model.gguf]                   every word the model knows and the label it leads to
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/.tools/go/bin:$PATH:/usr/local/go/bin"
command -v go >/dev/null || { echo "Go not found. Run ./setup.sh first."; exit 1; }
go build -o txt2gguf .

case "${1:-}" in
  "")
    ./txt2gguf train training.txt model.gguf
    echo; echo "Type a sentence to label it. Press Enter on an empty line to quit."
    while read -r -p "> " sentence && [[ -n $sentence ]]; do
      ./txt2gguf predict model.gguf "$sentence" || true
    done ;;
  train)
    ./txt2gguf train "${2:-training.txt}" "${3:-model.gguf}" ;;
  predict)
    [[ -n ${2:-} ]] || { echo 'Usage: ./run.sh predict "sentence" [model.gguf]'; exit 1; }
    ./txt2gguf predict "${3:-model.gguf}" "$2" ;;
  score)
    ./txt2gguf score "${3:-model.gguf}" "${2:-test.txt}" ;;
  triggers)
    ./txt2gguf triggers "${2:-model.gguf}" ;;
  *)
    echo 'Usage: ./run.sh [train [text file] [gguf file] | predict "sentence" [gguf file] | score [test file] [gguf file] | triggers [gguf file]]'; exit 1 ;;
esac

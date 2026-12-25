#!/usr/bin/env bash
# Checks for Go 1.21+, then builds the code writer and runs its tests.
# Usage: ./setup.sh [--yes]     (--yes installs Go without asking, if it is missing)
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/../.tools/go/bin:$PATH:/usr/local/go/bin"

go_ok() {
  command -v go >/dev/null 2>&1 || return 1
  local v major minor
  v=$(go env GOVERSION 2>/dev/null) || return 1
  v=${v#go}; major=${v%%.*}; minor=${v#*.}; minor=${minor%%[!0-9]*}
  [[ $major =~ ^[0-9]+$ && $minor =~ ^[0-9]+$ ]] || return 1
  (( major > 1 || minor >= 21 ))
}

echo "Checking for Go 1.21 or later..."
if ! go_ok && [[ -f ../setup.sh ]]; then
  echo "Not found, or too old. Running the main setup, which can install it..."
  bash ../setup.sh "$@"
  hash -r
fi
go_ok || { echo "Go 1.21 or later is needed. Install it from https://go.dev/dl/ and run setup again."; exit 1; }
echo "OK: $(go version)"

echo "Building and testing (this compiles and runs the example programs and their tests; the first time it can take a minute or two)..."
go vet .
go test -count=1 .
go build -o codegen .
echo "Setup complete. Next: ./train.sh"

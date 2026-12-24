#!/usr/bin/env bash
# Go writes the example messages and Node reads them, then the reverse.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

go run ./tools/play-messages write | node ts/tools/play-messages.ts read
node ts/tools/play-messages.ts write | go run ./tools/play-messages read

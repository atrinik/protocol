#!/usr/bin/env bash
set -euo pipefail

repository=$(git rev-parse --show-toplevel)
cd "${repository}"

test "$(buf --version)" = 1.72.0
test "$(protoc --version)" = "libprotoc 35.0"
test "$(protoc-gen-go --version)" = "protoc-gen-go v1.36.11"
test "$(protoc-gen-prost --version)" = 0.5.0

# protoc-gen-es, which writes the TypeScript, comes from the locked npm graph.
npm ci --prefix ts --ignore-scripts --no-audit --no-fund --loglevel=error

export BUF_CACHE_DIR=${BUF_CACHE_DIR:-/tmp/atrinik-protocol-buf-cache}

buf format --write
buf lint
buf generate
find crates/atrinik-protocol/src/generated -type f -name '*.rs' -exec sed -i \
  '1i// Copyright 2026 The Atrinik Project\n// SPDX-License-Identifier: MIT\n' \
  {} +
install -d gen/descriptor
# This published descriptor is for native consumers, not for browsers.
buf build --as-file-descriptor-set \
  --exclude-path proto/atrinik/play \
  --output gen/descriptor/atrinik-game-v1.binpb

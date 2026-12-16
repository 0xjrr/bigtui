#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
mkdir -p dist/preview
touch dist/preview/tests.log
exec tail -n 12 -F dist/preview/tests.log

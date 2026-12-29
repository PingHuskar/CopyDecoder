#!/bin/bash
# Runs the tests, then builds windows/CopyDecoder.exe (64-bit). Works from macOS or Linux.
set -euo pipefail
cd "$(dirname "$0")"
go test decoder.go decoder_test.go
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
go vet .
go build -trimpath -ldflags "-H=windowsgui -s -w" -o CopyDecoder.exe .
echo "Built windows/CopyDecoder.exe"

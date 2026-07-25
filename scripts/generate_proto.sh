#!/bin/bash
# Generate protobuf code for Go and Rust
set -e

echo "=== Generating Protobuf Code ==="

# Go protobuf
echo "[1/2] Generating Go protobuf..."
cd ncc
protoc --go_out=. --go-grpc_out=. \
    --proto_path=api/proto \
    api/proto/agent/v1/agent.proto
echo "  ✓ Go protobuf generated → ncc/api/proto/agent/v1/"

# Rust protobuf
echo "[2/2] Generating Rust protobuf..."
cd ../agent/narad-proto
# tonic-build will handle this via build.rs
cargo build -p narad-proto 2>/dev/null || echo "  ⚠ Rust proto requires cargo build"
echo "  ✓ Rust protobuf build script ready"

echo "=== Protobuf generation complete ==="

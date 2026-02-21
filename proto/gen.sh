#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
PROTO_DIR="$ROOT_DIR/proto"
THIRD_PARTY_DIR="$ROOT_DIR/third_party"

GOOGLEAPIS_DIR=""
if GOOGLEAPIS_DIR="$(go list -f '{{ .Dir }}' -m github.com/googleapis/googleapis 2>/dev/null)"; then
  :
else
  GW_MOD_DIR="$(go list -f '{{ .Dir }}' -m github.com/grpc-ecosystem/grpc-gateway/v2)"
  GOOGLEAPIS_DIR="$GW_MOD_DIR/third_party/googleapis"
fi

protoc -I "$PROTO_DIR" -I "$THIRD_PARTY_DIR" -I "$GOOGLEAPIS_DIR" \
  --go_out="$ROOT_DIR" --go_opt=paths=source_relative \
  --go-grpc_out="$ROOT_DIR" --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out="$PROTO_DIR" --grpc-gateway_opt=paths=source_relative,generate_unbound_methods=true \
  "$PROTO_DIR/auth.proto"

#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cargo build --manifest-path "$root/crates/notas-core/Cargo.toml" --target wasm32-unknown-unknown --release --lib
mkdir -p "$root/apps/web/public/wasm"
install -m 0644 "$root/target/wasm32-unknown-unknown/release/notas_core.wasm" "$root/apps/web/public/wasm/notas_core.wasm"

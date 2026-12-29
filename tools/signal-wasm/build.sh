#!/usr/bin/env bash
# Baut Signals libsignal samt Hülle für den Browser und legt das Ergebnis unter
# web/src/lib/chatE2ee/signal/ ab. Voraussetzungen: rustup, protoc und
# wasm-bindgen-cli in der Version aus Cargo.toml (siehe README.md).
#   ./build.sh          bauen
#   ./build.sh --check  bauen und mit den eingecheckten Dateien vergleichen
set -euo pipefail
cd "$(dirname "$0")"
OUT=../../web/src/lib/chatE2ee/signal
CHANNEL="$(sed -n 's/^channel = "\(.*\)"/\1/p' rust-toolchain.toml)"
WANT="$(sed -n 's/^wasm-bindgen = "=\(.*\)"/\1/p' Cargo.toml)"
export PATH="$PATH:$HOME/.cargo/bin"

die() { echo "Abbruch: $*" >&2; exit 1; }
command -v protoc >/dev/null || [ -n "${PROTOC:-}" ] || die "protoc fehlt (brew install protobuf oder PROTOC=<pfad>)"
[ "$(wasm-bindgen --version 2>/dev/null)" = "wasm-bindgen $WANT" ] \
  || die "wasm-bindgen $WANT fehlt: cargo install --locked wasm-bindgen-cli --version $WANT"

# Die gepinnte Toolchain direkt ansprechen: ein rustc aus Homebrew im PATH hätte
# sonst Vorrang und kennt das WASM-Ziel nicht.
RUSTC="$(rustup which --toolchain "$CHANNEL" rustc)" || die "rustup toolchain install $CHANNEL --target wasm32-unknown-unknown"
export RUSTC
BIN="$(dirname "$RUSTC")"
SYSROOT="$(dirname "$BIN")"
# macOS: rust-lld findet seine libLLVM sonst nicht.
export DYLD_FALLBACK_LIBRARY_PATH="$SYSROOT/lib"
# Keine Pfade dieses Rechners im Ergebnis (Reproduzierbarkeit, Datenschutz).
# RUSTFLAGS ersetzt .cargo/config.toml, daher steht getrandom hier noch einmal.
export RUSTFLAGS="--cfg getrandom_backend=\"wasm_js\" --remap-path-prefix=${CARGO_HOME:-$HOME/.cargo}=/cargo --remap-path-prefix=$PWD=/src --remap-path-prefix=$SYSROOT=/rust"

TARGET="${CARGO_TARGET_DIR:-$PWD/target}"
"$BIN/cargo" build --locked --release --target wasm32-unknown-unknown

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
wasm-bindgen --target web --out-dir "$TMP" --out-name signal \
  "$TARGET/wasm32-unknown-unknown/release/teamwerk_signal.wasm"
rm -f "$TMP/signal_bg.wasm.d.ts"
if grep -aqF "$HOME" "$TMP/signal_bg.wasm"; then die "lokaler Pfad im WASM"; fi

if [ "${1:-}" = --check ]; then
  diff -r --exclude=load.ts "$TMP" "$OUT" && echo "Stimmt mit den eingecheckten Dateien überein."
else
  mkdir -p "$OUT"
  cp "$TMP"/* "$OUT/"
  ls -l "$OUT"
fi

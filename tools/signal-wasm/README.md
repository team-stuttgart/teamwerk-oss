# signal-wasm

Thin browser wrapper around Signal's official Rust library
[`libsignal`](https://github.com/signalapp/libsignal) (AGPL-3.0, pinned by tag and `Cargo.lock`).
Signal publishes builds for Node, Android and iOS, but none for browsers. This crate only moves
bytes in and out and keeps the state as key/value rows; it contains no cryptography of its own.

The result is checked in at `web/src/lib/chatE2ee/signal/` so that building TeamWERK needs no Rust.
`load.ts` in that directory is hand-written, everything else is generated.

## Building

Needs `rustup`, `protoc` and `wasm-bindgen-cli` in the version from `Cargo.toml`:

```bash
rustup toolchain install "$(sed -n 's/^channel = "\(.*\)"/\1/p' rust-toolchain.toml)" --target wasm32-unknown-unknown
brew install protobuf
cargo install --locked wasm-bindgen-cli --version 0.2.131
./build.sh           # build and copy to web/src/lib/chatE2ee/signal/
./build.sh --check   # build and compare with the checked-in files
```

## Updating libsignal

Signal gives no stability promise for third parties. Change the tag in `Cargo.toml`, run
`cargo update -p libsignal-protocol`, build, then run `pnpm -C web test src/lib/chatE2ee` and
`make test-e2e`. Stored sessions must stay loadable: test with a device that was set up before the
update. Watch the release notes for security fixes; nobody else reports them to this project.

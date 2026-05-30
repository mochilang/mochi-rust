# mochi-rust

The MEP-73 Mochi + Rust crate bridge: a bidirectional path between
Mochi programs and crates.io. The bridge synthesises `extern "C"`
wrapper crates from rustdoc-JSON ingest, locks consumed crates in
`mochi.lock`, and publishes Mochi-authored Rust crates back to
crates.io via Sigstore-keyless trusted publishing.

This is the standalone home of the bridge that landed across phases
0-13 in the main mochi tree at `package3/rust/`. The code here is the
same code, restructured as an independent Go module so it can be
released, versioned, and reviewed on its own track.

## Layout

```
bridge/
  asyncbridge/   tokio runtime singleton + block_on entry (phase 11)
  build/         workspace synth + cargo build orchestration (phase 7)
  embedded/      no_std + alloc subset, default-features = false pin (phase 13)
  emit/          Mochi-side extern fn emitter (phase 5)
  errors/        SkipReason + BridgeError (phase 0)
  library/       TargetRustLibrary publish-direction emit + cbindgen (phase 9)
  lockfile/      mochi.lock [[rust-package]] schema + drift checker (phase 8)
  monomorphise/  [rust.monomorphise] manifest + per-instantiation wrappers (phase 12)
  publish/       crates.io upload + Sigstore OIDC bundle (phase 10)
  rustdoc/       rustdoc-types Go parser + ApiSurface walker (phase 2)
  semver/        cargo-flavoured semver parser (phase 1)
  sparse/        sparse-index client + content-addressed cache (phase 1)
  typemap/       closed type-mapping table + Mochi/FFI rendering (phase 3)
  wrapper/       extern-C wrapper synthesiser (phase 4)
parser/
  rust_import.go  `import rust "<crate>@<semver>" as <alias>` grammar (phase 6)
cmd/smoke/        Cargo-level smoke harness for CI; binds num_cpus::get
```

## Try it locally

```
go test ./...
go run ./cmd/smoke -out=smoke-out
cargo check --manifest-path=smoke-out/Cargo.toml
```

The smoke harness synthesises a wrapper crate that binds
`num_cpus::get() -> usize` (a tiny crate with no transitive deps) so
the full pipeline rustdoc -> typemap -> wrapper synth -> emit ->
cargo build can be gated on every push.

## Spec

The normative design lives in the main mochi tree at
`website/docs/mep/mep-0073.md`. The 12-note research bundle lives at
`website/docs/research/0073/`. The per-phase implementation tracking
pages live at `website/docs/implementation/0073/`.

## License

MIT.

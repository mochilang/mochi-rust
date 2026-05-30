// Command smoke emits a minimal wrapper crate that binds
// `num_cpus::get() -> usize` and writes it to <outdir>. CI runs
// `cargo check` on the result to gate the end-to-end synth + emit +
// cargo-build path on every push.
//
// num_cpus@1.16.0 is the smoke target: zero params, one scalar
// return, no transitive deps, and small enough that CI cold-cache
// build stays under a minute.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mochilang/mochi-rust/bridge/rustdoc"
	"github.com/mochilang/mochi-rust/bridge/wrapper"
)

func main() {
	outdir := flag.String("out", "smoke-out", "output directory for the synthesised wrapper crate")
	flag.Parse()

	surface := &rustdoc.ApiSurface{
		CrateName:    "num_cpus",
		CrateVersion: "1.16.0",
		Functions: []rustdoc.FunctionEntry{
			{
				ID:     "0:0",
				Path:   []string{"num_cpus", "get"},
				Inputs: nil,
				Output: &rustdoc.Type{Primitive: "usize"},
			},
		},
	}

	c := wrapper.Synth("num_cpus", "1.16.0", surface)
	if len(c.Functions) != 1 {
		fmt.Fprintf(os.Stderr, "smoke: expected 1 synthesised fn, got %d (skipped: %d)\n",
			len(c.Functions), len(c.Skipped))
		for _, s := range c.Skipped {
			fmt.Fprintf(os.Stderr, "  skipped: %s (%s) %s\n", s.ItemPath, s.Reason, s.Detail)
		}
		os.Exit(1)
	}

	libRS := wrapper.EmitLibRS(c)
	cargoTOML := wrapper.EmitCargoTOML(c)

	srcDir := filepath.Join(*outdir, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "smoke:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(*outdir, "Cargo.toml"), []byte(cargoTOML), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "smoke:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "lib.rs"), []byte(libRS), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "smoke:", err)
		os.Exit(1)
	}
	fmt.Printf("smoke: wrote %d-byte Cargo.toml and %d-byte src/lib.rs to %s\n",
		len(cargoTOML), len(libRS), *outdir)
}

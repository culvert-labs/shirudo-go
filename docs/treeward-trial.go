//go:build ignore

// Run in the disposable Go module described in treeward-proposal.md.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/culvert-labs/shirudo-go/status"
	treeward "github.com/treeward-ai/treeward/internal/runtime"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: trial <Python tests/fixtures directory> <Treeward checkout>")
	}
	root := os.Args[1]
	var manifest struct {
		Cases []struct {
			File   string
			SHA256 string
			Want   struct{ Host, Status string }
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "summary-v1.json"))
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		log.Fatal(err)
	}
	checked := 0
	for _, c := range manifest.Cases {
		if c.File == "" {
			continue
		}
		input, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(c.File)))
		if err != nil {
			log.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(input)) != c.SHA256 {
			log.Fatalf("%s: capture hash mismatch", c.File)
		}
		var adapter treeward.ShirudoStatus
		if err := json.Unmarshal(input, &adapter); err != nil {
			log.Fatal(err)
		}
		summary, err := status.Parse(input)
		if err != nil {
			log.Fatal(err)
		}
		var names []string
		if c.File == "upstream/target-loaded.json" {
			names = []string{"basic"}
		}
		if adapter.Status != c.Want.Status || summary.Status != c.Want.Status ||
			summary.Host != c.Want.Host || adapter.Hostname != "" ||
			!slices.Equal(adapter.UpatchesLoaded, names) {
			log.Fatalf("%s: projection mismatch", c.File)
		}
		fmt.Printf("%s: verdict=%s loaded=%v\n", c.File, summary.Status, adapter.UpatchesLoaded)
		checked++
	}
	if checked != 6 {
		log.Fatalf("expected six original reports, got %d", checked)
	}

	// Read the fake CLI's JSON as data from the pinned test, without running it.
	testSource, err := os.ReadFile(filepath.Join(os.Args[2], "internal/runtime/shirudo_test.go"))
	if err != nil {
		log.Fatal(err)
	}
	testSource = bytes.ReplaceAll(testSource, []byte("\r\n"), []byte("\n"))
	_, testBody, found := bytes.Cut(testSource, []byte("func TestShirudoStatusAndInventory("))
	_, afterMarker, markerFound := bytes.Cut(testBody, []byte("cat <<'JSON'\n"))
	fixture, _, endFound := bytes.Cut(afterMarker, []byte("\nJSON\n"))
	if !found || !markerFound || !endFound {
		log.Fatal("Treeward fixture missing from the pinned test")
	}
	var adapter treeward.ShirudoStatus
	if err := json.Unmarshal(fixture, &adapter); err != nil {
		log.Fatal(err)
	}
	if !slices.Equal(adapter.UpatchesLoaded, []string{"patch-a", "patch-b"}) || adapter.Hostname != "lab-vm-1" {
		log.Fatal("Treeward fixture projection mismatch")
	}
	if _, err := status.Parse(fixture); !errors.Is(err, status.ErrInvalidReport) {
		log.Fatalf("Treeward fixture: unexpected SDK result: %v", err)
	}
	fmt.Println("Treeward test fixture: adapter accepted, SDK rejected missing summary fields")

	// Synthetic: a valid summary with a malformed inventory extension.
	malformed := []byte(`{"schema":1,"version_id":"test","host":"demo","status":"ok","is_target":true,"is_operator":false,"reason":null,"upatches_loaded":42}`)
	if _, err := status.Parse(malformed); err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(malformed, &adapter); err == nil {
		log.Fatal("Treeward accepted a number for loaded upatches")
	}
	fmt.Println("Malformed inventory extension: adapter rejected, SDK accepted valid summary")
}

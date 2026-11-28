package status_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/culvert-labs/shirudo-go/status"
)

const manifestPath = "../testdata/conformance/summary-v1.json"

type wireSummary struct {
	Schema     int     `json:"schema"`
	VersionID  string  `json:"version_id"`
	Host       string  `json:"host"`
	Status     string  `json:"status"`
	IsTarget   bool    `json:"is_target"`
	IsOperator bool    `json:"is_operator"`
	Reason     *string `json:"reason"`
}

func (w wireSummary) summary() status.Summary {
	return status.Summary{
		Schema: w.Schema, VersionID: w.VersionID, Host: w.Host, Status: w.Status,
		IsTarget: w.IsTarget, IsOperator: w.IsOperator, Reason: w.Reason,
	}
}

type corpusCase struct {
	Name   string       `json:"name"`
	File   string       `json:"file"`
	SHA256 string       `json:"sha256"`
	Text   *string      `json:"text"`
	Hex    *string      `json:"hex"`
	Want   *wireSummary `json:"want"`
	Error  string       `json:"error"`
}

func readCorpus(tb testing.TB) []corpusCase {
	tb.Helper()
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		tb.Fatal(err)
	}
	var manifest struct {
		Profile string       `json:"profile"`
		Cases   []corpusCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		tb.Fatal(err)
	}
	if manifest.Profile != "shirudo-status-summary-v1" || len(manifest.Cases) == 0 {
		tb.Fatalf("invalid conformance manifest: profile %q, %d cases", manifest.Profile, len(manifest.Cases))
	}
	return manifest.Cases
}

func (c corpusCase) input(tb testing.TB) []byte {
	tb.Helper()
	switch {
	case c.File != "" && c.Text == nil && c.Hex == nil:
		data, _ := c.fileInput(tb)
		return data
	case c.Text != nil && c.File == "" && c.Hex == nil:
		return []byte(*c.Text)
	case c.Hex != nil && c.File == "" && c.Text == nil:
		data, err := hex.DecodeString(*c.Hex)
		if err != nil {
			tb.Fatalf("%s: %v", c.Name, err)
		}
		return data
	default:
		tb.Fatalf("%s: expected exactly one input source", c.Name)
		return nil
	}
}

// With a canonical corpus directory, every file case checks the original
// bytes. The default offline suite also exercises each case using the
// seven-field projections distributed with this module.
func (c corpusCase) fileInput(tb testing.TB) ([]byte, string) {
	tb.Helper()
	root := os.Getenv("SHIRUDO_CONFORMANCE_DIR")
	kind, relative := "full-report", c.File
	if root == "" {
		root = filepath.Dir(manifestPath)
		switch c.File {
		case "upstream/uninitialized.json":
			// The anonymous, uninitialized host report is shipped in full.
		case "upstream/operator.json", "upstream/target-boot.json", "upstream/target-inventory.json",
			"upstream/target-loaded.json", "upstream/target-unloaded.json":
			kind, relative = "summary-projection", filepath.Join("summaries", filepath.Base(c.File))
		default:
			tb.Fatalf("%s: no offline fixture specified for %q", c.Name, c.File)
		}
	}
	path := filepath.Join(root, filepath.FromSlash(relative))
	data, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	if kind == "full-report" {
		if sum := fmt.Sprintf("%x", sha256.Sum256(data)); sum != c.SHA256 {
			tb.Fatalf("%s: fixture SHA-256 %s, expected %s", c.Name, sum, c.SHA256)
		}
	} else {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			tb.Fatal(err)
		}
		if len(fields) != 7 {
			tb.Fatalf("%s: projection has %d fields, expected exactly seven", path, len(fields))
		}
		// Both entry points verify the values against c.Want in TestSharedConformance.
		for _, key := range []string{"schema", "version_id", "host", "status", "is_target", "is_operator", "reason"} {
			if _, present := fields[key]; !present {
				tb.Fatalf("%s: projection lacks field %q", path, key)
			}
		}
	}
	return data, kind + "/" + filepath.Base(c.File)
}

func TestSharedConformance(t *testing.T) {
	sentinels := map[string]error{
		"invalid": status.ErrInvalidReport, "unsupported_schema": status.ErrUnsupportedSchema,
		"limit": status.ErrLimit,
	}
	for _, c := range readCorpus(t) {
		t.Run(c.Name, func(t *testing.T) {
			data := c.input(t)
			for _, entry := range []struct {
				name string
				read func([]byte) (status.Summary, error)
			}{
				{"Parse", status.Parse},
				{"Decode", func(data []byte) (status.Summary, error) { return status.Decode(bytes.NewReader(data)) }},
			} {
				t.Run(entry.name, func(t *testing.T) {
					got, err := entry.read(data)
					if c.Want != nil && c.Error == "" {
						if err != nil || !reflect.DeepEqual(got, c.Want.summary()) {
							t.Fatalf("got (%+v, %v), want %+v", got, err, c.Want.summary())
						}
						return
					}
					sentinel, ok := sentinels[c.Error]
					if !ok || c.Want != nil {
						t.Fatalf("invalid expectation for %s", c.Name)
					}
					requireError(t, got, err, sentinel)
				})
			}
		})
	}
}

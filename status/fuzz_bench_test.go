package status_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"unicode/utf8"

	"github.com/culvert-labs/shirudo-go/status"
)

func FuzzParse(f *testing.F) {
	for _, c := range readCorpus(f) {
		f.Add(c.input(f))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := status.Parse(data)
		decoded, decodeErr := status.Decode(bytes.NewReader(data))
		if err != nil {
			for _, category := range []error{status.ErrInvalidReport, status.ErrUnsupportedSchema, status.ErrLimit} {
				if errors.Is(err, category) {
					requireError(t, decoded, decodeErr, category)
					requireError(t, got, err, category)
					return
				}
			}
			t.Fatalf("unclassified parse failure: %v", err)
		}
		if decodeErr != nil || !reflect.DeepEqual(got, decoded) {
			t.Fatalf("entry points disagree: Parse=%+v, Decode=(%+v, %v)", got, decoded, decodeErr)
		}
		if !utf8.Valid(data) || !json.Valid(data) || got.Schema != 1 {
			t.Fatal("accepted a document outside the schema-1 UTF-8 JSON profile")
		}
		// Compare known values to a second decoding of the original bytes.
		// Read keys by exact name. Go's normal struct decoder folds case.
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(data, &obj); err != nil {
			t.Fatal(err)
		}
		expected := wireSummary{}
		for key, dest := range map[string]any{
			"schema": &expected.Schema, "version_id": &expected.VersionID,
			"host": &expected.Host, "status": &expected.Status, "reason": &expected.Reason,
			"is_target": &expected.IsTarget, "is_operator": &expected.IsOperator,
		} {
			if key != "reason" && bytes.Equal(obj[key], []byte("null")) {
				t.Fatalf("accepted null for %q", key)
			}
			if err := json.Unmarshal(obj[key], dest); err != nil {
				t.Fatalf("accepted invalid %q: %v", key, err)
			}
		}
		if !reflect.DeepEqual(got, expected.summary()) {
			t.Fatalf("summary differs from original JSON: got %+v, expected %+v", got, expected)
		}
	})
}

func BenchmarkParse(b *testing.B) {
	for _, c := range readCorpus(b) {
		if c.File == "" {
			continue
		}
		data, name := c.fileInput(b)
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for b.Loop() {
				if _, err := status.Parse(data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkDecode(b *testing.B) {
	for _, c := range readCorpus(b) {
		if c.File == "" {
			continue
		}
		data, name := c.fileInput(b)
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for b.Loop() {
				if _, err := status.Decode(bytes.NewReader(data)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

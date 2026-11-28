package status_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/culvert-labs/shirudo-go/status"
)

const summaryJSON = `{"schema":1,"version_id":"build-7","host":"edge","status":"ok","is_target":true,"is_operator":false,"reason":null}`

func requireError(t *testing.T, got status.Summary, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want an error matching %v", err, want)
	}
	if !reflect.DeepEqual(got, status.Summary{}) {
		t.Fatalf("returned a partial summary on error: %+v", got)
	}
}

func TestParseSummary(t *testing.T) {
	want := status.Summary{
		Schema: 1, VersionID: "build-7", Host: "edge", Status: "ok", IsTarget: true,
	}
	got, err := status.Parse([]byte(summaryJSON))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse() = (%+v, %v), want %+v", got, err, want)
	}
}

func TestReasonAndIndependentRoles(t *testing.T) {
	for _, reason := range []string{"", "certificate unavailable"} {
		for _, target := range []bool{false, true} {
			for _, operator := range []bool{false, true} {
				doc := fmt.Sprintf(`{"schema":1,"version_id":"v","host":"h","status":"future","is_target":%t,"is_operator":%t,"reason":%q}`, target, operator, reason)
				got, err := status.Parse([]byte(doc))
				if err != nil || got.IsTarget != target || got.IsOperator != operator || got.Reason == nil || *got.Reason != reason || got.Status != "future" {
					t.Fatalf("Parse(%s) = (%+v, %v)", doc, got, err)
				}
			}
		}
	}
}

func TestReaderChunkBoundaries(t *testing.T) {
	want, err := status.Parse([]byte(summaryJSON))
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string]io.Reader{
		"one byte at a time": iotest.OneByteReader(strings.NewReader(summaryJSON)),
		"data with EOF":      iotest.DataErrReader(strings.NewReader(summaryJSON)),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := status.Decode(r)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("Decode() = (%+v, %v), want %+v", got, err, want)
			}
		})
	}
}

func TestDecodePreservesReadFailure(t *testing.T) {
	readErr := errors.New("input interrupted")
	// The byte sequence itself is complete. An I/O error still makes the read fail.
	r := iotest.DataErrReader(io.MultiReader(strings.NewReader(summaryJSON), iotest.ErrReader(readErr)))
	got, err := status.Decode(r)
	requireError(t, got, err, readErr)
}

type emptyReads struct {
	left int
}

func (r *emptyReads) Read([]byte) (int, error) {
	if r.left == 0 {
		return 0, io.EOF
	}
	r.left--
	return 0, nil
}

func TestDecodeHandlesEmptyReads(t *testing.T) {
	r := io.MultiReader(&emptyReads{left: 2}, strings.NewReader(summaryJSON))
	if _, err := status.Decode(r); err != nil {
		t.Fatalf("temporary empty reads: %v", err)
	}
	got, err := status.Decode(&emptyReads{left: 1000})
	requireError(t, got, err, io.ErrNoProgress)
	got, err = status.Decode(nil)
	requireError(t, got, err, status.ErrInvalidReport)
}

type brokenReader struct {
	negative bool
	err      error
}

func (r brokenReader) Read(p []byte) (int, error) {
	if r.negative {
		return -1, r.err
	}
	return len(p) + 1, r.err
}

func TestDecodeInvalidReaderCounts(t *testing.T) {
	for _, negative := range []bool{false, true} {
		for _, readErr := range []error{nil, io.EOF} {
			got, err := status.Decode(brokenReader{negative, readErr})
			if err == nil || !reflect.DeepEqual(got, status.Summary{}) {
				t.Fatalf("invalid reader (negative=%v, err=%v) produced (%+v, %v)", negative, readErr, got, err)
			}
			if errors.Is(err, status.ErrInvalidReport) || errors.Is(err, status.ErrLimit) || errors.Is(err, status.ErrUnsupportedSchema) {
				t.Fatalf("classified a broken io.Reader as a report failure: %v", err)
			}
		}
	}
	sentinel := errors.New("reader failed")
	got, err := status.Decode(brokenReader{true, sentinel})
	requireError(t, got, err, sentinel)
}

func TestLimits(t *testing.T) {
	prefix := summaryJSON[:len(summaryJSON)-1] + `,"extension":`
	t.Run("UTF-8 byte limit", func(t *testing.T) {
		base := []byte(prefix + `"é"}`)
		exact := append(base, bytes.Repeat([]byte(" "), status.MaxBytes-len(base))...)
		for _, run := range []struct {
			name string
			read func([]byte) (status.Summary, error)
		}{
			{"Parse", status.Parse},
			{"Decode", func(data []byte) (status.Summary, error) { return status.Decode(bytes.NewReader(data)) }},
		} {
			t.Run(run.name, func(t *testing.T) {
				if _, err := run.read(exact); err != nil {
					t.Fatalf("exact size boundary: %v", err)
				}
				got, err := run.read(append(exact, ' '))
				requireError(t, got, err, status.ErrLimit)
			})
		}
	})
	t.Run("container depth", func(t *testing.T) {
		nested := func(depth int) []byte {
			return []byte(prefix + strings.Repeat("[", depth-1) + "0" + strings.Repeat("]", depth-1) + "}")
		}
		if _, err := status.Parse(nested(64)); err != nil {
			t.Fatalf("depth 64: %v", err)
		}
		got, err := status.Parse(nested(65))
		requireError(t, got, err, status.ErrLimit)
	})
	t.Run("structural tokens", func(t *testing.T) {
		// One root, seven member separators, one array and one comma per extra element.
		const spare = 262144 - 9
		array := "[0" + strings.Repeat(",0", spare)
		if _, err := status.Parse([]byte(prefix + array + "]}")); err != nil {
			t.Fatalf("exact structural boundary: %v", err)
		}
		got, err := status.Parse([]byte(prefix + array + ",0]}"))
		requireError(t, got, err, status.ErrLimit)
	})
	t.Run("integer digits", func(t *testing.T) {
		for _, sign := range []string{"", "-"} {
			if _, err := status.Parse([]byte(prefix + sign + strings.Repeat("9", 128) + "}")); err != nil {
				t.Fatalf("128-digit integer: %v", err)
			}
			got, err := status.Parse([]byte(prefix + sign + strings.Repeat("9", 129) + "}"))
			requireError(t, got, err, status.ErrLimit)
		}
	})
}

func TestDecodeStopsAfterLimitProbe(t *testing.T) {
	data := bytes.Repeat([]byte{' '}, status.MaxBytes+1024)
	r := bytes.NewReader(data)
	got, err := status.Decode(r)
	requireError(t, got, err, status.ErrLimit)
	if consumed := len(data) - r.Len(); consumed > status.MaxBytes+1 {
		t.Errorf("consumed %d bytes, limit plus probe is %d", consumed, status.MaxBytes+1)
	}
}

func ExampleDecode() {
	report, err := status.Decode(strings.NewReader(`{"schema":1,"version_id":"build-7","host":"edge-01","status":"ok","is_target":true,"is_operator":false,"reason":null}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%s reports %s\n", report.Host, report.Status)
	// Output: edge-01 reports ok
}

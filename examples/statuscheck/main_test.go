package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestSavedReport(t *testing.T) {
	for _, tc := range []struct {
		file string
		exit int
		want string
	}{
		{"upstream/uninitialized.json", 1, `{"status":"lsm-off","reason":"LSM not attached, enforcement off"}`},
		{"summaries/target-loaded.json", 0, `{"status":"ok","reason":null}`},
	} {
		data, err := os.ReadFile("../../testdata/conformance/" + tc.file)
		if err != nil {
			t.Fatal(err)
		}
		var out, diag bytes.Buffer
		if got := check(bytes.NewReader(data), &out, &diag); got != tc.exit || out.String() != tc.want+"\n" || diag.Len() != 0 {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", tc.file, got, &out, &diag)
		}
	}
}

func TestUnknownVerdictAndUnreadableReport(t *testing.T) {
	const future = `{"schema":1,"version_id":"v","host":"n","status":"future","reason":"","is_target":true,"is_operator":false}`
	var out, diag bytes.Buffer
	if got := check(strings.NewReader(future), &out, &diag); got != 1 || out.String() != "{\"status\":\"future\",\"reason\":\"\"}\n" {
		t.Fatalf("future verdict: exit %d, stdout %q", got, &out)
	}
	out.Reset()
	if got := check(strings.NewReader("{}"), &out, &diag); got != 2 || out.Len() != 0 || diag.Len() == 0 {
		t.Fatalf("invalid report: exit %d, stdout %q, stderr %q", got, &out, &diag)
	}
}

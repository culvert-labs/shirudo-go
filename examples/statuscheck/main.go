// Command statuscheck applies the monitoring policy from Shirudo's operator
// guide to a single saved report. Collection and authentication are upstream.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/culvert-labs/shirudo-go/status"
)

func main() {
	os.Exit(check(os.Stdin, os.Stdout, os.Stderr))
}

func check(input io.Reader, output, diagnostics io.Writer) int {
	report, err := status.Decode(input)
	if err != nil {
		fmt.Fprintln(diagnostics, "Could not read status report")
		return 2
	}
	result := struct {
		Status string  `json:"status"`
		Reason *string `json:"reason"`
	}{report.Status, report.Reason}
	if err := json.NewEncoder(output).Encode(result); err != nil {
		fmt.Fprintln(diagnostics, "Could not write status result")
		return 2
	}
	if report.Status == "ok" {
		return 0
	}
	return 1
}

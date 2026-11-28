// Package status reads summaries from Shirudo's schema-1 status JSON.
// The status, reason and roles are claims made by the report producer.
package status

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// MaxBytes is the largest UTF-8 document accepted, including whitespace.
const MaxBytes = 8 << 20

var (
	// ErrInvalidReport identifies malformed JSON, ambiguous keys or invalid summary fields.
	ErrInvalidReport = errors.New("invalid Shirudo status report")
	// ErrUnsupportedSchema identifies a well-formed integer schema other than 1.
	ErrUnsupportedSchema = errors.New("unsupported Shirudo status schema")
	// ErrLimit identifies a document that exceeds a reader resource limit.
	ErrLimit = errors.New("Shirudo status report exceeds a reader limit")
)

// Summary holds the seven required fields. Reason is nil for an explicit JSON
// null. An absent reason is a format error. Status preserves unfamiliar verdicts.
type Summary struct {
	Schema     int
	VersionID  string
	Host       string
	Status     string
	IsTarget   bool
	IsOperator bool
	Reason     *string
}

// Decode reads a single report through EOF. It consumes at most MaxBytes+1
// bytes and preserves non-EOF reader errors. The caller owns the reader.
func Decode(r io.Reader) (Summary, error) {
	if r == nil {
		return Summary{}, fmt.Errorf("%w: nil reader", ErrInvalidReport)
	}
	var input bytes.Buffer
	var chunk [8192]byte
	for emptyReads := 0; ; {
		buf := chunk[:min(MaxBytes+1-input.Len(), len(chunk))]
		n, err := r.Read(buf)
		if err != nil && err != io.EOF {
			return Summary{}, err
		}
		if n < 0 || n > len(buf) {
			return Summary{}, fmt.Errorf("status: reader returned count %d for a %d-byte buffer", n, len(buf))
		}
		if n > MaxBytes-input.Len() {
			return Summary{}, fmt.Errorf("%w: input exceeds %d bytes", ErrLimit, MaxBytes)
		}
		input.Write(chunk[:n])
		if err == io.EOF {
			return Parse(input.Bytes())
		}
		if n == 0 {
			emptyReads++
			if emptyReads == 100 {
				return Summary{}, io.ErrNoProgress
			}
		} else {
			emptyReads = 0
		}
	}
}

// Parse reads a single UTF-8 JSON object. Unknown fields are ignored after
// syntax, Unicode, uniqueness and resource checks throughout the document.
// Within MaxBytes, Parse permits 64 nested containers, 262144 opening
// containers plus commas outside strings, and 128 decimal digits per integer.
// Invalid UTF-8 and isolated UTF-16 surrogate escapes are rejected.
// Parse never infers a verdict or verifies the authenticity of a report.
func Parse(data []byte) (Summary, error) {
	if err := checkWire(data); err != nil {
		return Summary{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	first, err := dec.Token()
	if err != nil || first != json.Delim('{') {
		return Summary{}, fmt.Errorf("%w: expected one JSON object", ErrInvalidReport)
	}
	fields := make(map[string]json.Token, 7)
	if err := readObject(dec, fields); err != nil {
		return Summary{}, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return Summary{}, fmt.Errorf("%w: trailing data", ErrInvalidReport)
	}

	schema, ok := fields["schema"].(json.Number)
	if !ok || !isInteger(schema) {
		return Summary{}, fmt.Errorf("%w: schema must be an integer", ErrInvalidReport)
	}
	if schema != "1" {
		return Summary{}, fmt.Errorf("%w: %s", ErrUnsupportedSchema, schema)
	}
	out := Summary{Schema: 1}
	if out.VersionID, ok = fields["version_id"].(string); !ok {
		return Summary{}, invalidField("version_id", "string")
	}
	if out.Host, ok = fields["host"].(string); !ok {
		return Summary{}, invalidField("host", "string")
	}
	if out.Status, ok = fields["status"].(string); !ok {
		return Summary{}, invalidField("status", "string")
	}
	if out.IsTarget, ok = fields["is_target"].(bool); !ok {
		return Summary{}, invalidField("is_target", "boolean")
	}
	if out.IsOperator, ok = fields["is_operator"].(bool); !ok {
		return Summary{}, invalidField("is_operator", "boolean")
	}
	reason, present := fields["reason"]
	if !present {
		return Summary{}, invalidField("reason", "string or null")
	}
	if reason != nil {
		s, ok := reason.(string)
		if !ok {
			return Summary{}, invalidField("reason", "string or null")
		}
		out.Reason = &s
	}
	return out, nil
}

func invalidField(name, kind string) error {
	return fmt.Errorf("%w: expected %s field %q", ErrInvalidReport, kind, name)
}

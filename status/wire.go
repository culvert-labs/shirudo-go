package status

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	maxDepth  = 64
	maxTokens = 262144 // opening containers plus commas, outside strings
	maxDigits = 128    // decimal digits in an integer token
)

// Bound nested and wide allocations before asking encoding/json to decode.
// encoding/json checks JSON grammar but silently replaces malformed Unicode.
func checkWire(data []byte) error {
	if len(data) > MaxBytes {
		return fmt.Errorf("%w: input exceeds %d bytes", ErrLimit, MaxBytes)
	}
	if !utf8.Valid(data) {
		return fmt.Errorf("%w: invalid UTF-8", ErrInvalidReport)
	}
	depth, tokens := 0, 0
	for i := 0; i < len(data); i++ {
		switch data[i] {
		case '"':
			end, err := stringEnd(data, i+1)
			if err != nil {
				return err
			}
			i = end
		case '[', '{':
			depth++
			tokens++
			if depth > maxDepth {
				return fmt.Errorf("%w: nesting exceeds %d", ErrLimit, maxDepth)
			}
		case ']', '}':
			depth--
			if depth < 0 {
				return fmt.Errorf("%w: unexpected closing delimiter", ErrInvalidReport)
			}
		case ',':
			tokens++
		}
		if tokens > maxTokens {
			return fmt.Errorf("%w: structural token count exceeds %d", ErrLimit, maxTokens)
		}
	}
	return nil
}

func stringEnd(data []byte, start int) (int, error) {
	for i := start; i < len(data); i++ {
		switch data[i] {
		case '"':
			return i, nil
		case '\\':
			i++
			if i < len(data) && data[i] == 'u' {
				first, ok := hexRune(data[i+1:])
				if !ok {
					return 0, fmt.Errorf("%w: invalid Unicode escape at byte %d", ErrInvalidReport, i-1)
				}
				i += 4
				if utf16.IsSurrogate(first) {
					// A surrogate is valid only as a high/low pair of adjacent escapes.
					if i+6 >= len(data) || data[i+1] != '\\' || data[i+2] != 'u' {
						return 0, fmt.Errorf("%w: unpaired surrogate at byte %d", ErrInvalidReport, i-5)
					}
					second, ok := hexRune(data[i+3:])
					if !ok || utf16.DecodeRune(first, second) == utf8.RuneError {
						return 0, fmt.Errorf("%w: invalid surrogate pair at byte %d", ErrInvalidReport, i-5)
					}
					i += 6
				}
			}
		}
	}
	return 0, fmt.Errorf("%w: unterminated string at byte %d", ErrInvalidReport, start-1)
}

func hexRune(data []byte) (rune, bool) {
	if len(data) < 4 {
		return 0, false
	}
	n, err := strconv.ParseUint(string(data[:4]), 16, 16)
	return rune(n), err == nil
}

func isInteger(n json.Number) bool {
	return !strings.ContainsAny(string(n), ".eE")
}

func readObject(dec *json.Decoder, summary map[string]json.Token) error {
	seen := make(map[string]struct{})
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return syntaxError(dec, err)
		}
		name, ok := key.(string)
		if !ok {
			return fmt.Errorf("%w: expected object key at byte %d", ErrInvalidReport, dec.InputOffset())
		}
		if _, dup := seen[name]; dup {
			return fmt.Errorf("%w: duplicate object member at byte %d", ErrInvalidReport, dec.InputOffset())
		}
		seen[name] = struct{}{}
		value, err := readValue(dec)
		if err != nil {
			return err
		}
		if summary != nil {
			switch name {
			case "schema", "version_id", "host", "status", "is_target", "is_operator", "reason":
				summary[name] = value
			}
		}
	}
	return closeContainer(dec, '}')
}

func readValue(dec *json.Decoder) (json.Token, error) {
	value, err := dec.Token()
	if err != nil {
		return nil, syntaxError(dec, err)
	}
	switch t := value.(type) {
	case json.Number:
		if isInteger(t) && len(strings.TrimPrefix(string(t), "-")) > maxDigits {
			return nil, fmt.Errorf("%w: integer exceeds %d digits", ErrLimit, maxDigits)
		}
	case json.Delim:
		switch t {
		case '{':
			return t, readObject(dec, nil)
		case '[':
			for dec.More() {
				if _, err := readValue(dec); err != nil {
					return nil, err
				}
			}
			return t, closeContainer(dec, ']')
		default:
			return nil, fmt.Errorf("%w: expected value at byte %d", ErrInvalidReport, dec.InputOffset())
		}
	}
	return value, nil
}

func closeContainer(dec *json.Decoder, want json.Delim) error {
	end, err := dec.Token()
	if err != nil {
		return syntaxError(dec, err)
	}
	if end != want {
		return fmt.Errorf("%w: expected %s at byte %d", ErrInvalidReport, want, dec.InputOffset())
	}
	return nil
}

func syntaxError(dec *json.Decoder, err error) error {
	return fmt.Errorf("%w at byte %d: %v", ErrInvalidReport, dec.InputOffset(), err)
}

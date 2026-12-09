package headers

import (
	"bytes"
	"fmt"
)

type Headers map[string]string

var ERROR_MALFORMED_FIELD = fmt.Errorf("malformed header")
var ERROR_MALFORMED_FIELD_NAME = fmt.Errorf("malformed field name")
var ERROR_MALFORMED_FIELD_VALUE = fmt.Errorf("malformed field value")
var CRLF = []byte("\r\n")
var SEPARATOR = []byte(":")

func NewHeaders() Headers {
	return map[string]string{}
}

func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, SEPARATOR, 2)
	if len(parts) != 2 {
		return "", "", ERROR_MALFORMED_FIELD
	}

	key := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(key, []byte(" ")) || bytes.HasPrefix(key, []byte(" ")) {
		return "", "", ERROR_MALFORMED_FIELD_NAME
	}
	return string(key), string(value), nil
}

func (h Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data, CRLF)
		if idx == -1 {
			break
		}

		if idx == 0 {
			done = true
			break
		}

		key, value, err := parseHeader(data[:idx])
		if err != nil {
			return read, false, err
		}
		read += idx + len(CRLF)
		h[key] = value
	}

	return read, done, nil
}

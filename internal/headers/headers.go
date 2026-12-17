package headers

import (
	"bytes"
	"fmt"
	"strings"
)

type Headers struct {
	headers map[string]string
}

var ERROR_MALFORMED_FIELD = fmt.Errorf("malformed header")
var ERROR_MALFORMED_FIELD_NAME = fmt.Errorf("malformed field name")
var ERROR_MALFORMED_FIELD_VALUE = fmt.Errorf("malformed field value")
var ERROR_INVALD_TOKEN = fmt.Errorf("invalid token")
var CRLF = []byte("\r\n")
var SEPARATOR = []byte(":")

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

func isToken(str string) bool {
	for _, ch := range str {
		found := false
		if ch >= 'A' && ch <= 'Z' ||
			ch >= 'a' && ch <= 'z' ||
			ch >= '0' && ch <= '9' {
			found = true
		}
		switch ch {
		case '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			found = true
		}
		if !found {
			return false
		}
	}
	return true
}

func (h *Headers) Get(name string) (string, bool) {
	str, ok := h.headers[strings.ToLower(name)]
	return str, ok
}

func (h *Headers) Set(name, value string) {
	name = strings.ToLower(name)
	if v, ok := h.headers[name]; ok {
		h.headers[name] = fmt.Sprintf("%s, %s", v, value)
	} else {
		h.headers[name] = value
	}
}

func (h *Headers) Replace(name, value string) {
	name = strings.ToLower(name)
	h.headers[name] = value
}

func (h *Headers) Delete(name string) {
	name = strings.ToLower(name)
	delete(h.headers, name)
}

func (h *Headers) ForEach(cb func(k, v string)) {
	for key, value := range h.headers {
		cb(key, value)
	}
}

func (h *Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data[read:], CRLF)
		if idx == -1 {
			// return 0, false, nil
			break
		}

		if idx == 0 {
			done = true
			read += len(CRLF)
			break
		}

		key, value, err := parseHeader(data[read : read+idx])
		if err != nil {
			return read, false, err
		}

		if key == "" || !isToken(key) {
			return 0, false, ERROR_INVALD_TOKEN
		}

		read += idx + len(CRLF)
		h.Set(key, value)

	}
	return read, done, nil
}

func parseHeader(fieldLine []byte) (string, string, error) {
	before, after, found := bytes.Cut(fieldLine, SEPARATOR)
	if !found {
		return "", "", ERROR_MALFORMED_FIELD
	}

	key := before
	value := bytes.TrimSpace(after)

	if bytes.HasSuffix(key, []byte(" ")) || bytes.HasPrefix(key, []byte(" ")) {
		return "", "", ERROR_MALFORMED_FIELD_NAME
	}
	return string(key), string(value), nil
}

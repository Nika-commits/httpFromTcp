package request

import (
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
	Headers     map[string]string
	Body        []byte
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	reqLine, _, err := parseRequestLine(string(data))
	if err != nil {
		return nil, err
	}

	return &Request{
		RequestLine: *reqLine,
	}, nil
}

const (
	SEPARATOR = "\r\n"
)

var ERROR_MALFORMED_REQ_LINE = fmt.Errorf("malformed request line")
var ERROR_UNSUPPORTED_HTTP_VERSION = fmt.Errorf("unsupported http version")

func parseRequestLine(data string) (*RequestLine, string, error) {
	before, after, ok := strings.Cut(data, SEPARATOR)
	if !ok {
		return nil, data, ERROR_MALFORMED_REQ_LINE
	}

	reqLine := before
	restOfMsg := after

	parts := strings.Split(reqLine, " ")
	if len(parts) != 3 {
		return nil, restOfMsg, ERROR_MALFORMED_REQ_LINE
	}

	httpVersion := strings.Split(parts[2], "/")
	if len(httpVersion) != 2 || httpVersion[0] != "HTTP" || httpVersion[1] != "1.1" {
		return nil, restOfMsg, ERROR_UNSUPPORTED_HTTP_VERSION
	}

	rl := &RequestLine{
		Method:        parts[0],
		RequestTarget: parts[1],
		HttpVersion:   httpVersion[1],
	}

	return rl, restOfMsg, nil
}

package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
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
	delimeter := []byte("\r\n")
	index := bytes.Index(data, delimeter)
	if index == -1 {
		return nil, errors.New("invalid request line: missing CRLF")
	}

	reqLine := string(data[:index])

	reqLineArray := strings.Fields(reqLine)

	if len(reqLineArray) != 3 {
		return nil, fmt.Errorf("incomplete req line: %s", reqLineArray)
	}

	protocol, version, found := strings.Cut(reqLineArray[2], "/")
	if !found || protocol != "HTTP" || version == "" {
		return nil, fmt.Errorf("invalid HTTP version")
	}

	result := Request{
		RequestLine: RequestLine{
			Method:        reqLineArray[0],
			RequestTarget: reqLineArray[1],
			HttpVersion:   version,
		},
	}

	return &result, nil
}

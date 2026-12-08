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
		return nil, errors.New(err.Error())
	}
	delimeter := []byte("\r\n")
	index := bytes.Index(data, delimeter)

	reqLine := string(data[:index])

	reqLineArray := strings.Fields(reqLine)

	if len(reqLineArray) != 3 {
		return nil, fmt.Errorf("incomplete req line: %s", reqLineArray)
	}

	version := strings.Split(reqLineArray[2], "/")
	if len(version) < 1 {
		return nil, fmt.Errorf("version: %s", version)
	}
	v := version[1]

	result := Request{
		RequestLine: RequestLine{
			Method:        reqLineArray[0],
			RequestTarget: reqLineArray[1],
			HttpVersion:   v,
		},
	}

	return &result, nil
}

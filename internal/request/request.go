package request

import (
	"bytes"
	"fmt"
	"io"
	"strconv"

	"github.com/Nika-commits/httpFromTcp/internal/headers"
)

type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        []byte
	state       parserState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

var ERROR_MALFORMED_REQ_LINE = fmt.Errorf("malformed request line")
var ERROR_UNSUPPORTED_HTTP_VERSION = fmt.Errorf("unsupported http version")
var ERROR_REQUEST_IN_ERROR_STATE = fmt.Errorf("error: trying to read data in a done state")
var ERROR_UNKNOWN_SIZE = fmt.Errorf("error: unknown size")
var SEPARATOR = []byte("\r\n")
var HTTP_VERSION = []byte("HTTP/1.1")

type parserState string

const (
	StateInit    parserState = "init"
	StateDone    parserState = "done"
	StateError   parserState = "error"
	StateHeaders parserState = "headers"
	StateBody    parserState = "body"
	BufferSize   int         = 1024
)

func getIntHeader(h *headers.Headers, name string, defaultValue int) int {
	valueStr, exists := h.Get(name)
	if !exists {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func newRequest() *Request {
	return &Request{
		state:   StateInit,
		Headers: headers.NewHeaders(),
		Body:    []byte(""),
	}
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0
	for {
		currentData := data[read:]

		switch r.state {
		case StateError:
			return 0, ERROR_REQUEST_IN_ERROR_STATE

		case StateInit:
			rl, parsedBytes, err := parseRequestLine(currentData)
			if err != nil {
				return 0, err
			}

			if parsedBytes == 0 {
				return 0, nil
			}

			r.RequestLine = *rl
			read += parsedBytes
			r.state = StateHeaders

		case StateHeaders:
			n, done, err := r.Headers.Parse(currentData)
			if err != nil {
				return 0, err
			}
			if n == 0 {
				return read, nil
			}
			read += n

			if done {
				r.state = StateBody
			}

		case StateBody:
			contentLength := getIntHeader(r.Headers, "content-length", 0)
			if contentLength == 0 {
				r.state = StateDone
				break
			}

			remaining := min(contentLength-len(r.Body), len(currentData))
			r.Body = append(r.Body, currentData[:remaining]...)
			read += remaining

			if len(r.Body) == contentLength {
				r.state = StateDone
			} else {
				return read, nil
			}

		case StateDone:
			return read, nil
		default:
			panic("should not reach here ever")
		}
	}
}

func (r *Request) done() bool {
	return r.state == StateDone || r.state == StateError
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()
	buf := make([]byte, BufferSize)
	bufLen := 0

	for !request.done() {
		n, err := reader.Read(buf[bufLen:])
		//TODO: later
		if err != nil {
			return nil, err
		}
		bufLen += n
		readN, err := request.parse(buf[:bufLen])
		if err != nil {
			return nil, err
		}

		copy(buf, buf[readN:bufLen])
		bufLen -= readN
	}

	return request, nil
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	reqLine, _, ok := bytes.Cut(data, SEPARATOR)
	if !ok {
		return nil, 0, nil
	}

	read := len(reqLine) + len(SEPARATOR)
	parts := bytes.Split(reqLine, []byte(" "))
	if len(parts) != 3 {
		return nil, 0, ERROR_MALFORMED_REQ_LINE
	}

	if !bytes.Equal(parts[2], HTTP_VERSION) {
		return nil, len(reqLine), ERROR_UNSUPPORTED_HTTP_VERSION
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   "1.1",
	}

	return rl, read, nil
}

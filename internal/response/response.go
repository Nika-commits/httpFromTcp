package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/Nika-commits/httpFromTcp/internal/headers"
)

type StatusCode int16

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	msg := []byte{}
	switch statusCode {
	case StatusOK:
		msg = []byte("HTTP/1.1 200 OK")
	case StatusBadRequest:
		msg = []byte("HTTP/1.1 400 Bad Request")
	case StatusInternalServerError:
		msg = []byte("HTTP/1.1 500 Internal Server Error")
	default:
		return fmt.Errorf("unrecognized status code: %d", statusCode)
	}

	_, err := w.Write(msg)
	_, err = w.Write([]byte("\r\n"))
	return err
}

func GetDefaultHeades(contentLen int) *headers.Headers {
	headers := headers.NewHeaders()

	headers.Set("Content-Length", strconv.Itoa(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")

	return headers
}

func WriteHeaders(w io.Writer, headers *headers.Headers) error {
	b := []byte{}
	headers.ForEach(func(k, v string) {
		b = fmt.Appendf(b, "%s: %s\r\n", k, v)
	})
	b = append(b, "\r\n"...)
	_, err := w.Write(b)
	return err
}

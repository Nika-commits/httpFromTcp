package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/Nika-commits/httpFromTcp/internal/headers"
)

type Writer struct {
	writer io.Writer
	state  WriterState
}

type StatusCode int16
type WriterState string

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500

	WritingStatusLine WriterState = "writeStatusLine"
	WritingHeaders    WriterState = "writeHeaders"
	WritingBody       WriterState = "WriteBody"
)

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		writer: w,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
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

	_, err := w.writer.Write(msg)
	_, err = w.writer.Write([]byte("\r\n"))
	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	b := []byte{}
	headers.ForEach(func(k, v string) {
		b = fmt.Appendf(b, "%s: %s\r\n", k, v)
	})
	b = append(b, "\r\n"...)
	_, err := w.writer.Write(b)
	return err

}

func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.writer.Write(p)
	return n, err
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	b := []byte{}
	h.ForEach(func(k, v string) {
		b = fmt.Appendf(b, "%s: %s\r\n", k, v)
	})
	b = append(b, "\r\n"...)
	_, err := w.writer.Write(b)
	return err
}

func GetDefaultHeades(contentLen int) *headers.Headers {
	headers := headers.NewHeaders()

	headers.Set("Content-Length", strconv.Itoa(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")

	return headers
}

package server

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/Nika-commits/httpFromTcp/internal/request"
	"github.com/Nika-commits/httpFromTcp/internal/response"
)

type Server struct {
	listener net.Listener
	closed   atomic.Bool
	handler  Handler
}

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, req *request.Request) *HandlerError

func Serve(port int, handler Handler) (*Server, error) {
	add := fmt.Sprintf(":%d", port)
	l, err := net.Listen("tcp", add)
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: l,
		handler:  handler,
	}

	go s.listen()
	return s, nil
}

func (s *Server) Close() error {
	err := s.listener.Close()
	if err != nil {
		return err
	}
	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed.Load() {
				return
			}
			log.Printf("accept error: %v", err)
			continue
		}
		go s.writeTo(conn)
	}
}

func (s *Server) writeTo(conn net.Conn) {
	defer conn.Close()
	w := response.NewWriter()
	r, err := request.RequestFromReader(conn)
	headers := response.GetDefaultHeades(0)
	if err != nil {
		response.WriteStatusLine(conn, response.StatusBadRequest)
		response.WriteHeaders(conn, headers)
		return

	}
	writerBuf := bytes.NewBuffer([]byte{})
	var body []byte = nil
	var status response.StatusCode = response.StatusOK
	handlerError := s.handler(writerBuf, r)

	if handlerError != nil {
		status = handlerError.StatusCode
		body = []byte(handlerError.Message)
	} else {
		body = writerBuf.Bytes()
	}

	headers.Replace("Content-Length", fmt.Sprintf("%d", len(body)))
	response.WriteStatusLine(conn, status)
	response.WriteHeaders(conn, headers)
	conn.Write(body)
}

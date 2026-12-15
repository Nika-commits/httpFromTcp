package server

import (
	"bytes"
	"fmt"
	"io"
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

type Handler func(w io.Writer, req *request.Request) *HandlerError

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
	headers := response.GetDefaultHeades(0)
	r, err := request.RequestFromReader(conn)
	if err != nil {
		response.WriteStatusLine(conn, response.StatusBadRequest)
		response.WriteHeaders(conn, headers)
		return
	}
	buf := bytes.NewBuffer([]byte{})
	handlerError := s.handler(buf, r)
	if handlerError != nil {
		response.WriteStatusLine(conn, response.StatusBadRequest)
		response.WriteHeaders(conn, headers)
		conn.Write([]byte(handlerError.Message))
	}

	body := buf.Bytes()
	headers.Replace("Content-Length", fmt.Sprintf("%d", len(body)))
	response.WriteStatusLine(conn, response.StatusOK)
	response.WriteHeaders(conn, headers)

	conn.Write(body)
}

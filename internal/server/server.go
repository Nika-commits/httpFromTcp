package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync/atomic"

	"github.com/Nika-commits/httpFromTcp/internal/request"
	"github.com/Nika-commits/httpFromTcp/internal/response"
)

type HandlerError struct {
	statusCode int16
	message    string
}

type Handler func(w io.Writer, req *request.Request) *HandlerError

type Server struct {
	listener net.Listener
	closed   atomic.Bool
}

func Serve(port int, handler Handler) (*Server, error) {
	add := fmt.Sprintf(":%d", port)
	l, err := net.Listen("tcp", add)
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: l,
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
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	headers := response.GetDefaultHeades(0)
	response.WriteStatusLine(conn, response.StatusOK)
	response.WriteHeaders(conn, headers)
}

func (h *HandlerError) handle(w *io.Writer) {

}

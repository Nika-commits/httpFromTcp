package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Nika-commits/httpFromTcp/internal/request"
	"github.com/Nika-commits/httpFromTcp/internal/response"
	"github.com/Nika-commits/httpFromTcp/internal/server"
)

const PORT = 42069

func main() {
	server, err := server.Serve(PORT, func(w *response.Writer, req *request.Request) *server.HandlerError {
		h := response.GetDefaultHeades(0)
		body := respond200()
		status := response.StatusOK
		target := req.RequestLine.RequestTarget

		switch {
		case target == "/yourproblem":
			body = respond400()
			status = response.StatusBadRequest

		case target == "/myproblem":
			body = respond500()
			status = response.StatusInternalServerError

		case strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/stream"):
			// path := strings.TrimPrefix(target, "/httpbin/")
			res, err := http.Get("https://httpbingo.org/" + target[len("/httpbin"):])
			if err != nil {
				body = respond500()
				status = response.StatusInternalServerError
			} else {
				w.WriteStatusLine(response.StatusOK)
				h.Delete("Content-Length")
				h.Set("Transfer-Encoding", "chunked")
				h.Replace("Content-Type", "text/plain")
				w.WriteHeaders(*h)

				for {
					data := make([]byte, 32)
					n, err := res.Body.Read(data)
					if err != nil {
						break
					}
					w.WriteBody(fmt.Appendf(nil, "%x\r\n", n))
					w.WriteBody(data[:n])
					w.WriteBody([]byte("\r\n"))
				}
				w.WriteBody([]byte("0\r\n\r\n"))
			}
		default:
			body = respond200()
			status = response.StatusOK
		}
		h.Replace("Content-Length", fmt.Sprintf("%d", len(body)))
		h.Replace("Content-Type", "text/html")
		w.WriteStatusLine(status)
		w.WriteHeaders(*h)
		w.WriteBody(body)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}

	defer server.Close()
	log.Println("Server started on port ", PORT)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}

func respond400() []byte {
	return []byte(`
<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)
}

func respond500() []byte {
	return []byte(`
		<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
		</html>`)
}

func respond200() []byte {
	return []byte(`
		<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
		</html>`)
}

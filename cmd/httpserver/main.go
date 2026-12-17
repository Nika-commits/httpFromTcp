package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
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
		switch req.RequestLine.RequestTarget {
		case "/yourproblem":
			body = respond400()
			status = response.StatusBadRequest

		case "/myproblem":
			body = respond500()
			status = response.StatusInternalServerError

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

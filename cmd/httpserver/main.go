package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Nika-commits/httpFromTcp/internal/headers"
	"github.com/Nika-commits/httpFromTcp/internal/request"
	"github.com/Nika-commits/httpFromTcp/internal/response"
	"github.com/Nika-commits/httpFromTcp/internal/server"
)

const PORT = 42069

func main() {
	server, err := server.Serve(PORT, func(w *response.Writer, req *request.Request) {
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

		case target == "/video":
			v, _ := os.ReadFile("assets/vim.mp4")
			h.Replace("Content-Type", "video/mp4")
			h.Replace("content-length", fmt.Sprintf("%d", len(v)))
			w.WriteStatusLine(response.StatusOK)
			w.WriteHeaders(*h)
			w.WriteBody(v)
			return

		case strings.HasPrefix(target, "/httpbin/"):
			res, err := http.Get("https://httpbingo.org/" + target[len("/httpbin"):])
			if err != nil {
				body = respond500()
				status = response.StatusInternalServerError
			} else {
				w.WriteStatusLine(response.StatusOK)
				h.Delete("Content-Length")
				h.Set("Transfer-Encoding", "chunked")
				h.Replace("Content-Type", "text/plain")
				h.Set("Trailer", "X-Content-SHA256")
				h.Set("Trailer", "X-Content-Length")
				w.WriteHeaders(*h)

				fullbody := []byte{}
				for {
					data := make([]byte, 32)
					n, err := res.Body.Read(data)
					if n > 0 {
						fullbody = append(fullbody, data[:n]...)
						w.WriteBody(fmt.Appendf(nil, "%x\r\n", n))
						w.WriteBody(data[:n])
						w.WriteBody([]byte("\r\n"))
					}

					if err != nil {
						break
					}
				}
				w.WriteBody([]byte("0\r\n"))
				trailers := headers.NewHeaders()
				out := sha256.Sum256(fullbody)
				trailers.Set("X-Content-Sha256", toStr(out[:]))
				trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(fullbody)))
				w.WriteHeaders(*trailers)
				w.WriteBody([]byte("\r\n"))
				return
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

func toStr(bytes []byte) string {
	var out strings.Builder
	for _, b := range bytes {
		fmt.Fprintf(&out, "%02x", b)
	}
	return out.String()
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

package main

import (
	"fmt"
	"log"
	"net"

	"github.com/Nika-commits/httpFromTcp/internal/request"
)

func main() {
	listerner, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("error", err)
	}
	defer listerner.Close()

	for {
		conn, err := listerner.Accept()
		if err != nil {
			log.Fatal("connError", err)
		}

		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal("error", err)
		}
		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)
		fmt.Println("Headers:")
		req.Headers.ForEach(func(key, val string) {
			fmt.Printf("- %s: %s\n", key, val)
		})
		fmt.Println("Body:")
		fmt.Printf("%s", req.Body)
	}

}

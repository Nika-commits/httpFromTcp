package main

import (
	"bufio"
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

		reader := bufio.NewReader(conn)

		req, err := request.RequestFromReader(reader)

		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s", req.RequestLine.HttpVersion)
	}

}

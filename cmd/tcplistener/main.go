package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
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

		fmt.Printf("Connection accepted to port: %s\n", conn.RemoteAddr())

		for line := range getLinesChannel(conn) {
			fmt.Println(line)
		}

		fmt.Printf("Connection closed with port: %s\n", conn.RemoteAddr())
	}

}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string, 1)
	go func() {
		defer f.Close()
		defer close(ch)
		str := ""
		buffer := make([]byte, 8)
		for {
			n, err := f.Read(buffer)
			if n == 0 {
				break
			}
			if err != nil {
				break
			}

			data := buffer[:n]

			if i := bytes.IndexByte(data, '\n'); i != -1 {
				str += string(data[:i])
				data = data[i+1:]
				ch <- str
				str = ""
			}
			str += string(data)
		}

		if len(str) != 0 {
			ch <- str
		}
	}()

	return ch
}

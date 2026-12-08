package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	listener, rErr := net.ResolveUDPAddr("udp", ":42069")
	if rErr != nil {
		log.Fatal("error", rErr)
	}
	conn, cErr := net.DialUDP("udp", nil, listener)
	if cErr != nil {
		log.Fatal("error", cErr)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("error", err)
			break
		}
		_, wErr := conn.Write([]byte(input))
		if wErr != nil {
			log.Fatal("error", wErr)
			break
		}

	}

}

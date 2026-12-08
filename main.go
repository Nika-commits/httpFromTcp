package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func main(){
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("error", "error", err)
	}

	lines := getLinesChannel(file)
	 for line := range lines {
		 fmt.Printf("read: %s\n", line)
	 }
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string, 1)

		go func(){
			defer close(ch)
			defer f.Close()
			str := ""
			buffer := make([]byte, 8)
			for {
				n, err := f.Read(buffer)
				data := buffer[:n]
				if err != nil {
					break
				}

				if i := bytes.IndexByte(data, '\n'); i != -1 {
					str += string(data[:i])
					data = data [i + 1:]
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


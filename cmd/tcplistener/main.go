package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

func main() {
	fmt.Println("starting tcplistener...")

	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println("connection accepted: ", conn.RemoteAddr())

		linesChan := getLinesChannel(conn)
		for line := range linesChan {
			fmt.Println(line)
		}

		fmt.Println("connection closed: ", conn.RemoteAddr())
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	lines := make(chan string)
	go func() {
		defer close(lines)
		defer f.Close()
		var currentLine strings.Builder
		for {
			chunkSize := 8
			buffer := make([]byte, chunkSize)
			_, err := f.Read(buffer)
			if err != nil {
				// Flush what's in currentLine to print the last line
				if currentLine.String() != "" {
					lines <- currentLine.String()
				}
				if err == io.EOF {
					break
				} else {
					fmt.Println("encountered parsing error: ", err.Error())
				}
			}

			// Prints everything on previous lines
			currentLine.Write(buffer)
			parts := strings.Split(currentLine.String(), "\n")
			n := len(parts)
			for i := 0; i < n-1; i++ {
				lines <- parts[i]
			}
			currentLine.Reset()
			currentLine.Write([]byte(parts[n-1]))
		}
	}()

	return lines
}

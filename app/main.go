package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func HandleClient(c net.Conn) {
	defer c.Close()
	b := make([]byte, 1_000)
	for {
		n, err := c.Read(b)
		if err != nil {
			if err == io.EOF {
				fmt.Println("connection closed")
			} else {
				fmt.Println("error reading from client:", err.Error())
			}
			return
		}
		s := string(b[:n])
		fmt.Println(s)
		_, err = c.Write([]byte("+PONG\r\n"))
		if err != nil {
			fmt.Println("Error while writing:", err.Error())
			return
		}
	}
}

func main() {

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
		c, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go HandleClient(c)
	}
}

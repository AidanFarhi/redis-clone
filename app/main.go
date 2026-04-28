package main

import (
	"fmt"
	"net"
	"os"
)

func HandlePings(c net.Conn) {
	b := make([]byte, 1000)
	for {
		_, err := c.Read(b)
		if err != nil {
			fmt.Println("Error reading bytes: ", err.Error())
			return
		}
		c.Write([]byte("+PONG\r\n"))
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
		go HandlePings(c)
	}
}

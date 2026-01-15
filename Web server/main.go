package main

import (
	"fmt"
	"net"
)

func main() {
	//listening on TCP port 8080
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("Listening on :8080")

	// Accept a single connection (blocking)
	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("Client connected")

	// Read raw bytes from the connection
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		panic(err)
	}

	fmt.Println("Received data:")
	fmt.Println(string(buffer[:n]))

	// Close connection (defer conn.close(), happens after the surrounded function ends)
	fmt.Println("Connection closed")
}

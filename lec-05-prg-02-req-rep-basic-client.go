package main

import (
	"fmt"

	zmq "github.com/pebbe/zmq4"
)

func main() {
	context, _ := zmq.NewContext()
	fmt.Println("Connecting to hello world server…")
	socket, _ := context.NewSocket(zmq.REQ)
	socket.Connect("tcp://localhost:5555")

	for request_num := 0; request_num < 10; request_num++ {
		fmt.Printf("Sending request %d ...\n", request_num)
		socket.Send("Hello", 0)
		message, _ := socket.Recv(0)
		fmt.Printf("Received reply %d [%s]\n", request_num, message)
	}
}

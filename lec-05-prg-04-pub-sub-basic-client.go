package main

import (
	"fmt"

	zmq "github.com/pebbe/zmq4"
)

func main() {
	context, _ := zmq.NewContext()
	socket, _ := context.NewSocket(zmq.SUB)

	fmt.Println("Collecting updates from weather server...")
	socket.Connect("tcp://localhost:5556")

}

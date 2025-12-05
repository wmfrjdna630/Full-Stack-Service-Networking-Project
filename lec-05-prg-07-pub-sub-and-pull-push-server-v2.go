package main

import (
	"fmt"

	zmq "github.com/pebbe/zmq4"
)

func main() {
	context, _ := zmq.NewContext()
	publisher, _ := context.NewSocket(zmq.PUB)
	publisher.Bind("tcp://*:5557")
	collector, _ := context.NewSocket(zmq.PULL)
	collector.Bind("tcp://*:5558")

	for {
		message, _ := collector.Recv(0)
		fmt.Printf("server: publishing update => %s\n", message)
		publisher.Send(message, 0)
	}
}

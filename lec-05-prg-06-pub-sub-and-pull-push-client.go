package main

import (
	"fmt"

	"math/rand"

	"time"

	zmq "github.com/pebbe/zmq4"
)

func main() {
	context, _ := zmq.NewContext()
	subscriber, _ := context.NewSocket(zmq.SUB)
	subscriber.SetSubscribe("")
	subscriber.Connect("tcp://localhost:5557")
	publisher, _ := context.NewSocket(zmq.PUSH)
	publisher.Connect("tcp://localhost:5558")

	rand.Seed(time.Now().UnixNano())

	poller := zmq.NewPoller()
	poller.Add(subscriber, zmq.POLLIN)

	for {
		sockets, _ := poller.Poll(100 * time.Millisecond)
		if len(sockets) > 0 {
			message, _ := subscriber.Recv(0)
			fmt.Printf("I: received message %s\n", message)
		} else {
			randNumber := rand.Intn(100) + 1
			if randNumber < 10 {
				publisher.Send(fmt.Sprintf("%d", randNumber), 0)
				fmt.Printf("I: sending message %d\n", randNumber)
			}
		}
	}
}

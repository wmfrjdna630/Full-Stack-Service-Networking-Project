package main

import (
	"fmt"

	"math/rand"

	"os"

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

	clientID := os.Args[1]
	rand.Seed(time.Now().UnixNano())

	poller := zmq.NewPoller()
	poller.Add(subscriber, zmq.POLLIN)

	for {
		sockets, _ := poller.Poll(100 * time.Millisecond)
		if len(sockets) > 0 {
			message, _ := subscriber.Recv(0)
			fmt.Printf("%s: receive status => %s\n", clientID, message)
		} else {
			randNumber := rand.Intn(100)
			if randNumber < 10 {
				time.Sleep(1 * time.Second)
				message := fmt.Sprintf("(%s:ON)", clientID)
				publisher.Send(message, 0)
				fmt.Printf("%s: send status - activated\n", clientID)
			} else if randNumber > 90 {
				time.Sleep(1 * time.Second)
				message := fmt.Sprintf("(%s:OFF)", clientID)
				publisher.Send(message, 0)
				fmt.Printf("%s: send status - deactivated\n", clientID)
			}
		}
	}
}

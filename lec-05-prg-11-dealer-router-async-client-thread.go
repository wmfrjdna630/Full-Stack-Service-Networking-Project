package main

import (
	"fmt"

	"os"

	"time"

	zmq "github.com/pebbe/zmq4"
)

func recvHandler(socket *zmq.Socket, poller *zmq.Poller, identity string) {
	for {
		sockets, _ := poller.Poll(1000 * time.Millisecond)
		if len(sockets) > 0 {
			msg, _ := socket.Recv(0)
			fmt.Printf("%s received: %s\n", identity, msg)
		}
	}
}

func clientTask(id string) {
	context, _ := zmq.NewContext()
	socket, _ := context.NewSocket(zmq.DEALER)
	defer socket.Close()

	identity := id
	socket.SetIdentity(identity)
	socket.Connect("tcp://localhost:5570")
	fmt.Printf("Client %s started\n", identity)

	poller := zmq.NewPoller()
	poller.Add(socket, zmq.POLLIN)

	go recvHandler(socket, poller, identity)

	reqs := 0
	for {
		reqs = reqs + 1
		fmt.Printf("Req #%d sent..\n", reqs)
		socket.Send(fmt.Sprintf("request #%d", reqs), 0)
		time.Sleep(1 * time.Second)
	}
}

func main() {
	go clientTask(os.Args[1])
	select {}
}

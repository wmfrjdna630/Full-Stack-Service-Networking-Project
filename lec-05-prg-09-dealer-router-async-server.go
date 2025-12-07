package main

import (
	"fmt"

	"os"

	"strconv"

	zmq "github.com/pebbe/zmq4"
)

func serverWorker(context *zmq.Context, id int) {
	worker, _ := context.NewSocket(zmq.DEALER)
	defer worker.Close()

	worker.Connect("inproc://backend")
	fmt.Printf("Worker#%d started\n", id)

	for {
		parts, _ := worker.RecvMessage(0)
		ident := parts[0]
		msg := parts[1]

		fmt.Printf("Worker#%d received %s from %s\n", id, msg, ident)
		worker.SendMessage(ident, msg)
	}
}

func main() {
	numServer, _ := strconv.Atoi(os.Args[1])

	context, _ := zmq.NewContext()
	defer context.Term()

	frontend, _ := context.NewSocket(zmq.ROUTER)
	defer frontend.Close()
	frontend.Bind("tcp://*:5570")

	backend, _ := context.NewSocket(zmq.DEALER)
	defer backend.Close()
	backend.Bind("inproc://backend")

	for i := 0; i < numServer; i++ {
		go serverWorker(context, i)
	}

	zmq.Proxy(frontend, backend, nil)
}

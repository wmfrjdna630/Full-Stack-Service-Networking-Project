package main

import (
	"fmt"

	"math/rand"

	zmq "github.com/pebbe/zmq4"
)

func main() {
	fmt.Println("Publishing updates at weather server...")

	context, _ := zmq.NewContext()
	socket, _ := context.NewSocket(zmq.PUB)
	socket.Bind("tcp://*:5556")

	for {
		zipcode := rand.Intn(99999) + 1
		temperature := rand.Intn(215) - 80
		relhumidity := rand.Intn(50) + 10

		message := fmt.Sprintf("%d %d %d", zipcode, temperature, relhumidity)
		socket.Send(message, 0)
	}
}

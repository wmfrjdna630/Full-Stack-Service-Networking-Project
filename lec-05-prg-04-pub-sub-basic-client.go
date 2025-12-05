package main

import (
	"fmt"

	"os"

	"strconv"

	"strings"

	zmq "github.com/pebbe/zmq4"
)

func main() {
	context, _ := zmq.NewContext()
	socket, _ := context.NewSocket(zmq.SUB)

	fmt.Println("Collecting updates from weather server...")
	socket.Connect("tcp://localhost:5556")

	zip_filter := "10001"
	if len(os.Args) > 1 {
		zip_filter = os.Args[1]
	}
	socket.SetSubscribe(zip_filter)

	total_temp := 0
	update_nbr := 0
	for ; update_nbr < 20; update_nbr++ {
		message, _ := socket.Recv(0)
		parts := strings.Split(message, " ")
		zipcode := parts[0]
		temperature_str := parts[1]
		relhumidity := parts[2]

		temperature, _ := strconv.Atoi(temperature_str)
		total_temp += temperature

		_ = zipcode
		_ = relhumidity

		fmt.Printf("Receive temperature for zipcode '%s' was %s F\n", zip_filter, temperature_str)
		
	}

	fmt.Printf("Average temperature for zipcode '%s' was %d F\n", zip_filter, total_temp/(update_nbr))
}

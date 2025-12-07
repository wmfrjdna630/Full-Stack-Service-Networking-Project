package main

import (
	"fmt"

	"math/rand"

	"net"

	"os"

	"strings"

	"time"

	zmq "github.com/pebbe/zmq4"
)

func searchNameserver(ipMask string, localIPAddr string, portNameserver int) string {
	context, _ := zmq.NewContext()
	req, _ := context.NewSocket(zmq.SUB)
	for last := 1; last < 255; last++ {
		targetIPAddr := fmt.Sprintf("tcp://%s.%d:%d", ipMask, last, portNameserver)
		req.Connect(targetIPAddr)
		req.SetRcvtimeo(2000 * time.Millisecond)
		req.SetSubscribe("NAMESERVER")
	}
	res, err := req.Recv(0)
	if err != nil {
		return ""
	}
	resList := strings.Split(res, ":")
	if resList[0] == "NAMESERVER" {
		return resList[1]
	}
	return ""
}

func beaconNameserver(localIPAddr string, portNameserver int) {
	context, _ := zmq.NewContext()
	socket, _ := context.NewSocket(zmq.PUB)
	socket.Bind(fmt.Sprintf("tcp://%s:%d", localIPAddr, portNameserver))
	fmt.Printf("local p2p name server bind to tcp://%s:%d.\n", localIPAddr, portNameserver)
	for {
		time.Sleep(1 * time.Second)
		msg := fmt.Sprintf("NAMESERVER:%s", localIPAddr)
		socket.Send(msg, 0)
	}
}

func userManagerNameserver(localIPAddr string, portSubscribe int) {
	userDB := []string{}
	context, _ := zmq.NewContext()
	socket, _ := context.NewSocket(zmq.REP)
	socket.Bind(fmt.Sprintf("tcp://%s:%d", localIPAddr, portSubscribe))
	fmt.Printf("local p2p db server activated at tcp://%s:%d.\n", localIPAddr, portSubscribe)
	for {
		userReq, _ := socket.Recv(0)
		userDB = append(userDB, userReq)
		userReqList := strings.Split(userReq, ":")
		fmt.Printf("user registration '%s' from '%s'.\n", userReqList[1], userReqList[0])
		socket.Send("ok", 0)
	}
}

func relayServerNameserver(localIPAddr string, portChatPublisher int, portChatCollector int) {
	context, _ := zmq.NewContext()
	publisher, _ := context.NewSocket(zmq.PUB)
	publisher.Bind(fmt.Sprintf("tcp://%s:%d", localIPAddr, portChatPublisher))
	collector, _ := context.NewSocket(zmq.PULL)
	collector.Bind(fmt.Sprintf("tcp://%s:%d", localIPAddr, portChatCollector))
	fmt.Printf("local p2p relay server activated at tcp://%s:%d & %d.\n", localIPAddr, portChatPublisher, portChatCollector)
	for {
		message, _ := collector.Recv(0)
		fmt.Printf("p2p-relay:<==> %s\n", message)
		publisher.Send(fmt.Sprintf("RELAY:%s", message), 0)
	}
}

func getLocalIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		hostname, err := os.Hostname()
		if err != nil {
			return "127.0.0.1"
		}
		addrs, err := net.LookupIP(hostname)
		if err != nil || len(addrs) == 0 {
			return "127.0.0.1"
		}
		for _, addr := range addrs {
			if ipv4 := addr.To4(); ipv4 != nil {
				return ipv4.String()
			}
		}
		return "127.0.0.1"
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage is 'go run lec-05-prg-12-p2p-dechat.go _user-name_'.")
		return
	}

	fmt.Println("starting p2p chatting program.")

	ipAddrP2PServer := ""
	portNameserver := 9001
	portChatPublisher := 9002
	portChatCollector := 9003
	portSubscribe := 9004

	userName := os.Args[1]
	ipAddr := getLocalIP()
	ipMask := ipAddr[:strings.LastIndex(ipAddr, ".")]

	fmt.Println("searching for p2p server.")

	nameServerIPAddr := searchNameserver(ipMask, ipAddr, portNameserver)
	if nameServerIPAddr == "" {
		ipAddrP2PServer = ipAddr
		fmt.Println("p2p server is not found, and p2p server mode is activated.")
		go beaconNameserver(ipAddr, portNameserver)
		fmt.Println("p2p beacon server is activated.")
		go userManagerNameserver(ipAddr, portSubscribe)
		fmt.Println("p2p subsciber database server is activated.")
		go relayServerNameserver(ipAddr, portChatPublisher, portChatCollector)
		fmt.Println("p2p message relay server is activated.")
	} else {
		ipAddrP2PServer = nameServerIPAddr
		fmt.Printf("p2p server found at %s, and p2p client mode is activated.\n", ipAddrP2PServer)
	}

	fmt.Println("starting user registration procedure.")

	dbClientContext, _ := zmq.NewContext()
	dbClientSocket, _ := dbClientContext.NewSocket(zmq.REQ)
	dbClientSocket.Connect(fmt.Sprintf("tcp://%s:%d", ipAddrP2PServer, portSubscribe))
	dbClientSocket.Send(fmt.Sprintf("%s:%s", ipAddr, userName), 0)
	recv, _ := dbClientSocket.Recv(0)
	if recv == "ok" {
		fmt.Println("user registration to p2p server completed.")
	} else {
		fmt.Println("user registration to p2p server failed.")
	}

	fmt.Println("starting message transfer procedure.")

	relayClient, _ := zmq.NewContext()
	p2pRx, _ := relayClient.NewSocket(zmq.SUB)
	p2pRx.SetSubscribe("RELAY")
	p2pRx.Connect(fmt.Sprintf("tcp://%s:%d", ipAddrP2PServer, portChatPublisher))
	p2pTx, _ := relayClient.NewSocket(zmq.PUSH)
	p2pTx.Connect(fmt.Sprintf("tcp://%s:%d", ipAddrP2PServer, portChatCollector))

	fmt.Println("starting autonomous message transmit and receive scenario.")

	rand.Seed(time.Now().UnixNano())
	poller := zmq.NewPoller()
	poller.Add(p2pRx, zmq.POLLIN)

	for {
		sockets, _ := poller.Poll(100 * time.Millisecond)
		if len(sockets) > 0 {
			message, _ := p2pRx.Recv(0)
			messageList := strings.Split(message, ":")
			fmt.Printf("p2p-recv::<<== %s:%s\n", messageList[1], messageList[2])
		} else {
			randNum := rand.Intn(100) + 1
			if randNum < 10 {
				time.Sleep(3 * time.Second)
				msg := fmt.Sprintf("(%s,%s:ON)", userName, ipAddr)
				p2pTx.Send(msg, 0)
				fmt.Printf("p2p-send::==>> %s\n", msg)
			} else if randNum > 90 {
				time.Sleep(3 * time.Second)
				msg := fmt.Sprintf("(%s,%s:OFF)", userName, ipAddr)
				p2pTx.Send(msg, 0)
				fmt.Printf("p2p-send::==>> %s\n", msg)
			}
		}
	}
}

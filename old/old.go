package old

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"main.go/listen"
)

func WriteToPeerFromFile(peerSocket string, wg *sync.WaitGroup, message []byte) {
	defer wg.Done()

	conn, err := net.DialTimeout("tcp", peerSocket, 10*time.Second) // init a connection
	if err != nil {
		log.Fatal("Error connecting to peer:\n", err)
	}
	defer conn.Close() // make sure it closes gracefully

	fmt.Println("Connection initialised")

	_, err = conn.Write(message) // write a message to the conn
	if err != nil {
		log.Println("Error writing to peer:", err)
		return
	}

	fmt.Println("Written bytes:", len(message)) // print how many bytes it sent
}

func WriteToPeerFromCLI(peerSocket string, wg *sync.WaitGroup) {
	defer wg.Done()

	scanner := bufio.NewScanner(os.Stdin)
	var conn net.Conn
	var err error
	for {
		errorCheck := true
		for errorCheck {
			conn, err = net.DialTimeout("tcp", peerSocket, 10*time.Second) // init a connection
			if err != nil {
				fmt.Println("Error connecting to peer, retrying in 10 seconds.")
				time.Sleep(time.Second * 10)
			} else {
				errorCheck = false
			}
		}

		fmt.Println("Enter text:\n")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error reading input:", err)
			}
			return
		}
		input := scanner.Text() // removes trailing whitetext etc.
		_, err := conn.Write(append([]byte(input), byte('\n')))

		if err != nil {
			fmt.Println("Error writing to IP", err)
		}
		conn.Close()
	}
}

func main() {
	var wg sync.WaitGroup

	//var dataBytes []byte = fileToBytes("/home/cgtv32/Documents/p2ptest/test.txt") // hard coded for tests, points to self for testing
	peerSocket := "192.168.0.14:30303"

	var writeMode string = os.Args[1]

	wg.Add(1)
	switch writeMode {
	case "false":
		go listen.Listen(30303, &wg)
		wg.Wait()
	case "true":
		go write.WriteToPeerFromCLI(peerSocket, &wg)
		wg.Wait()
	}

}

package listen

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	cryptography "main.go/encryption"
)

func Listen(port int, wg *sync.WaitGroup) {
	defer wg.Done()

	listenerPort := fmt.Sprintf(":%d", port)

	listener, err := net.Listen("tcp", listenerPort)
	if err != nil {
		log.Fatal("Error creating listener:", err)
	}
	defer listener.Close()

	fmt.Println("Listener initialised")

	for {
		conn, err := listener.Accept() // blocks until a client connects (not until a message arrives)
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		// handle each peer connection concurrently
		go func(c net.Conn) {
			defer c.Close()

			// create the reader per active connection
			reader := bufio.NewReader(c)

			receivedData, err := reader.ReadString('\n')
			if err != nil {
				log.Fatal("Error reading data:\n", err)
			}

			if strings.Contains(receivedData, "ELC|") {
				var label []byte
				keyPair := handleEncryptionExchange(c)
				receivedData, err = reader.ReadString('\n')
				if err != io.EOF {
					log.Fatalf("An error occured reading encrypted file contents:\n%s\n%s", err, receivedData)
				}

				fmt.Println(string(cryptography.DecryptData(keyPair.PrivateKey, []byte(receivedData), label)))

			}

		}(conn)
	}
}

func handleEncryptionExchange(inputConn net.Conn) cryptography.EncryptionPair {
	keyPair := cryptography.GetRSAKeys()

	host, _, err := net.SplitHostPort(inputConn.RemoteAddr().String())
	if err != nil {
		log.Fatal("An error occured when changing splitting the port:\n", err)
	}

	// recombine the host with the new port "30304"
	updatedAddr := net.JoinHostPort(host, "30304")

	var conn net.Conn
	// wait for listener sequence
	errorCheck := true
	for errorCheck {
		conn, err = net.DialTimeout("tcp", updatedAddr, 10*time.Second) // init a connection
		if err != nil {
			fmt.Println("Error connecting to peer, retrying in 10 seconds.\n", err)
			time.Sleep(time.Second * 10)
		} else {
			errorCheck = false
		}
	}
	pubPEM, err := cryptography.EncodePublicKeyToPEM(keyPair.PublicKey)
	if err != nil {
		log.Fatal("Error when encoding public key to PEM:\n", err)
	}
	_, err = conn.Write(pubPEM)

	if err != nil {
		log.Fatal("Error when sending public key to peer:\n", err)
	}

	err = conn.Close()
	if err != nil {
		log.Fatal("An error occured when closing the listener's writing connection:\n", err)
	}

	return keyPair
}

package write

import (
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	cryptography "main.go/encryption"
)

/*
func getPublicIP() (string, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("https://api.ipify.org?format=text")
	if err != nil {
		fmt.Println("Error fetching IP:", err)
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response:", err)
		return "", err
	}

	ip := strings.TrimSpace(string(body))
	return ip, err
}
*/

func SendEncryptedFile(ip string, data []byte, closePortChan chan interface{}) error {
	defer close(closePortChan)

	var label []byte

	listener, err := net.Listen("tcp", ":30304") // init listener
	if err != nil {
		log.Fatal("Error creating listener:", err)
	}
	defer listener.Close() // ensure it exits gracefully

	fmt.Println("Listener initialised")

	//	========================
	//  FINISH LISTENER SEQUENCE
	//	========================

	peerSocket := net.JoinHostPort(ip, strconv.Itoa(30303))

	var conn net.Conn
	// wait for listener sequence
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

	_, err = conn.Write(append(fmt.Appendf(nil, "ELC|"), byte('\n'))) // send request for an encrypted line
	if err != nil {
		log.Fatal("Error writing ELC to peer:\n", err)
	}

	inputConn, err := listener.Accept() // blocks until a connection is received
	if err != nil {
		log.Println("Error accepting connection:\n", err)
	}

	receivedData, err := io.ReadAll(inputConn) // read data until a newline
	if err != nil {
		log.Println("Error reading data:", err)
	}

	if strings.Contains(string(receivedData), "BEGIN PUBLIC KEY") { // check if the response includes PEM encoding
		fmt.Println(string(receivedData))
		publicKey, err := cryptography.ParseRSAPubKeyFromPemStr([]byte(receivedData))
		if err != nil {
			log.Fatal("Error converting pubKeyString to public key:\n", err)
		}

		ciphertext := cryptography.EncryptData(publicKey, data, label) // abstraction my beloved

		_, err = conn.Write(ciphertext) // write the ciphertext to the peer

		return nil

	} else {
		log.Fatal("Did not receive valid response: ", receivedData)
	}
	return nil
}

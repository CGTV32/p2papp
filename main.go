package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/p2p/nat"
	cryptography "main.go/encryption"
	"main.go/listen"
	"main.go/write"
)

//"main.go/frontend"

/*
PLAN
1. All file transfer is encrypted by default
2. All file transfer is RSA with 2048 bit keys
3. IP addresses will be abstracted with an algorithm that converts it to a session code.
4. Session codes are not re-usable.
5. Authentication will be covered in the future
6. Port is always assumed to be 30303
*/

// handles the NAT, opening ports when needed.
// channel closePort is used to close the port when the program is done transferring the file
func natHandler(closePort chan interface{}, wg *sync.WaitGroup) {
	wg.Done()
	// discover a UPnP or NAT-PMP gateway on the local network
	natMapper := nat.Any()

	extPort, err := natMapper.AddMapping("TCP", 30303, 30303, "my-custom-p2p-app-listener", time.Second*-1) // open the UPnP port to make sure it can listen
	if err != nil {
		log.Fatalf("Failed to map port (is UPnP disabled on router or firewall rule disallowing?): %v\n", err)
	}

	// clean up and close the port when done
	defer natMapper.DeleteMapping("TCP", int(extPort), 30303)

	<-closePort // blocks the function from finishing
}

func fileToBytes(filePath string) []byte {

	content, err := os.ReadFile(filePath) // returns raw bytes :)
	if err != nil {
		log.Fatalf("Failed to read file: %s", err)
	}

	return content

}

func readLine(s *bufio.Scanner) (string, error) {
	if !s.Scan() {
		if err := s.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return s.Text(), nil
}

func getPublicIP() (string, error) {
	// set a timeout so the program doesnt hang if the network is slow
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get("https://ipify.org")
	if err != nil {
		return "", fmt.Errorf("failed to request public IP: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	ipStr := strings.TrimSpace(string(body))

	// validate that the returned string is actually a valid IP address
	if net.ParseIP(ipStr) == nil {
		return "", fmt.Errorf("invalid IP received: %s", ipStr)
	}

	return ipStr, nil
}

func getPrivateIP() (string, error) {
	// UDP is connectionless, so no actual network traffic is sent to 8.8.8.8
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", fmt.Errorf("failed to determine local IP: %w", err)
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

func main() {

	var wg sync.WaitGroup
	closePortChan := make(chan interface{})

	wg.Add(1)
	go natHandler(closePortChan, &wg)

	fmt.Println("Are you:\n[1] - Transmitting\n[2] - Receiving")
	scanner := bufio.NewScanner(os.Stdin) // scan stdin (user input from the terminal)

	userOption, err := readLine(scanner)
	if err != nil {
		log.Fatal("Error reading input:\n", err)
	}

	switch userOption {
	case "1":
		fmt.Println("Enter the session code:\n")
		sessionID, err := readLine(scanner)
		if err != nil {
			log.Fatal("Error reading user input:\n", err)
		}
		targetIP, err := cryptography.ExtractSessionID(sessionID)
		if err != nil {
			log.Fatal("Error when extracting IP:\n", err)
		}
		fmt.Println("Extracted IP:\n", targetIP)

		fmt.Println("Enter the file path of the file to send:\n")
		targetFile, err := readLine(scanner)
		if err != nil {
			log.Fatal("Error reading user input:\n", err)
		}

		err = write.SendEncryptedFile(targetIP, fileToBytes(targetFile), closePortChan)

	case "2":
		now := time.Now()

		fmt.Println("Are you sending over:\n[1] - Local Network\n[2] - Internet")
		userOption, err := readLine(scanner)
		if err != nil {
			log.Fatal("Error when reading user input:\n", err)
		}

		switch userOption {
		case "1":
			privateIP, err := getPrivateIP()
			if err != nil {
				log.Fatal("An error occured when getting the private IP:\n", err)
			}
			sessionID, err := cryptography.GenerateSessionID(privateIP, now.Format("2006-01-02"), now.Add(-2*time.Minute).Format("15:04"))
			if err != nil {
				log.Fatal("An error occured when generating the session ID:\n", err)
			}
			fmt.Println("Give this code to the transmitter:\n", sessionID)
			listen.Listen(30303, &wg)
		case "2":
			publicIP, err := getPublicIP()
			if err != nil {
				log.Fatal("An error occured when getting the public IP:\n", err)
			}
			sessionID, err := cryptography.GenerateSessionID(publicIP, now.Format("2006-01-02"), now.Add(-2*time.Minute).Format("15:04"))
			if err != nil {
				log.Fatal("An error occured when generating the session ID:\n", err)
			}
			fmt.Println("Give this code to the transmitter:\n", sessionID)
			listen.Listen(30303, &wg)
		}

	default:
		log.Fatal("You entered ", userOption, ", please enter a valid option")
	}
}

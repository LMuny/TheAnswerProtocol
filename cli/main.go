package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"net"
	"os"
	"strings"
)

//go:embed map_ascii.txt
var asciiMap string

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Connection failed:", err)
		return
	}
	defer conn.Close()

	go func() {
		reader := bufio.NewScanner(conn)
		for reader.Scan() {
			fmt.Println(reader.Text())
		}
		if err := reader.Err(); err != nil {
			fmt.Println("Read error:", err)
		}
		fmt.Println("Disconnected from server")
		os.Exit(0)
	}()

	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		line := input.Text()

		// MAP est géré par le client, sans passer par le serveur
		if strings.ToUpper(strings.TrimSpace(line)) == "MAP" {
			fmt.Println(asciiMap)
			continue
		}

		// Tout le reste est envoyé au serveur
		conn.Write([]byte(line + "\n"))
	}
	if err := input.Err(); err != nil {
		fmt.Println("Input error:", err)
	}
}

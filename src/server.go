package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"slices"
	"strings"
)

func ft_connection(conn net.Conn, users *[]string) {
	defer conn.Close()

	// First message when someone try to connect the server
	conn.Write([]byte("OK hello proto=1\n"))

	USER_NAME := ""
	reader := bufio.NewScanner(conn)

	// Attend le connect utilisateur
	for (USER_NAME == "") && (reader.Scan()) {
		line := reader.Text()
		line = strings.TrimSpace(line)
		value := strings.Split(line, " ")
		command := value[0]
		arg := strings.Join(value[1:], " ")

		switch {
		case command == "CONNECT":
			if arg != "" {
				USER_NAME = strings.ToLower(arg)
				if slices.Contains(*users, USER_NAME) {
					conn.Write([]byte("ERR 201 NAME_IN_USE\n"))
				} else {
					USER_NAME = strings.ToLower(arg)
					*users = append(*users, USER_NAME)
					conn.Write([]byte("OK connected\n"))
				}
			} else {
				conn.Write([]byte("MUST BE CONNECTED: use 'CONNECT <username>'\n"))
			}
		default:
			conn.Write([]byte("MUST BE CONNECTED: use 'CONNECT <username>'\n"))
		}
	}

	// Check errors
	err := reader.Err()
	if err != nil {
		fmt.Print("[STDERR]: ", err)
	}

	for reader.Scan() {
		line := reader.Text()
		line = strings.TrimSpace(line)
		// value := strings.Split(line, " ")
		// command := value[0]
		// arg := strings.Join(value[1:], " ")

	}

}

func main() {
	// Launch server with 'go run server.go'
	// Join with 'nc localhost 8080'

	// Create an empty list of users
	var users []string

	// Infinite loop, accept all the connections
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go ft_connection(conn, &users)
	}
}

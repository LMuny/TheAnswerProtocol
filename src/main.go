package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	// Launch server with 'go run server.go'
	// Join with 'nc localhost 8080'

	// Take all the value of the map
	map_value, err := LoadWorld("world.json")
	if err != nil {
		log.Fatal(err)
	}
	err = ValidateWorld(map_value)
	if err != nil {
		log.Fatal(err)
	}
	// Create a server, for take all the future infos.
	server := &Server{players: make(map[string]*Player), server_map: map_value, groups: make(map[string][]*Player)}
	fmt.Print()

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
		go server.ft_connection(conn)
	}
}

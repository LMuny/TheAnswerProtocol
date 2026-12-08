package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"slices"
	"strings"
	"sync"
)

// Player structure, with player datas.
type Player struct {
	name     string
	HP       int
	position string
	items    []string
	conn     net.Conn
}

// Server structure, with player map and mutex.
type Server struct {
	mutex      sync.Mutex
	players    map[string]*Player
	server_map map[string]Planet
	groups     map[string][]*Player
}

// Check if a player already exist. If not, add it to server struct.
func (s *Server) ft_addPlayer(p *Player) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	name := strings.ToLower(p.name)
	if _, pres := s.players[name]; pres {
		return false
	} else {
		s.players[name] = p
		return true
	}
}

// Delete the user from the server struct (e.g. if leaving).
func (s *Server) ft_removePlayer(p *Player) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	name := strings.ToLower(p.name)
	delete(s.players, name)
}

func (s *Server) ft_connection(conn net.Conn) {
	defer conn.Close()

	// First message when someone try to connect the server
	conn.Write([]byte("OK hello proto=1\n"))

	var player *Player

	defer func() {
		if player != nil {
			for key := range s.groups {
				if slices.Contains(s.groups[key], player) == true {
					command_GROUP_LEAVE(s, player)
				}
			}
			s.ft_removePlayer(player)
		}
	}()

	reader := bufio.NewScanner(conn)

	// Wait the text from the client.
	for reader.Scan() {
		line := reader.Text()
		line = strings.TrimSpace(line)
		arg_split := strings.Split(line, " ")

		command := strings.ToUpper(arg_split[0])
		arg := strings.Join(arg_split[1:], " ")

		// if the player are not already connected.
		if player == nil {
			if command != "CONNECT" || arg == "" {
				conn.Write([]byte("ERR 102 NOT_CONNECTED\n"))
				continue
			}
			p := Player{name: arg, conn: conn, HP: 100, position: "loc.terra"}
			if s.ft_addPlayer(&p) == false {
				conn.Write([]byte("ERR 201 NAME_IN_USE\n"))
				continue
			}
			player = &p
			conn.Write([]byte("OK connected\n"))
			continue
		}

		switch {
		// Command QUIT
		case command == "QUIT":
			conn.Write([]byte("OK bye\n"))
			return

		// Command WHO
		case command == "WHO":
			command_WHO(s, conn)

		// Command CHAT
		case command == "CHAT":
			command_CHAT(s, arg, player.name)

		// Command GROUP
		case command == "GROUP":
			if len(arg_split) < 2 {
				conn.Write([]byte("ERR 101 BAD_ARGUMENTS - Must be CREATE, INVITE, JOIN, LEAVE\n"))
				continue
			}
			switch strings.ToUpper(arg_split[1]) {
			case "CREATE":
				command_GROUP_CREATE(s, player, arg_split)
			case "LEAVE":
				command_GROUP_LEAVE(s, player)
			case "INVITE":
				command_GROUP_INVITE(s, player, arg_split)
			case "JOIN":
				command_GROUP_JOIN(s, player, arg_split)
			// A ENLEVER !!!!!!
			case "STATUS":
				fmt.Print(s.groups)
			default:
				conn.Write([]byte("ERR 101 BAD_ARGUMENTS - Must be CREATE, INVITE, JOIN, LEAVE\n"))
			}

		// Command not available
		default:
			conn.Write([]byte("ERR 404 UNKNOW_COMMAND\n"))
		}
	}

	// if they are an error when checking the client entry.
	err := reader.Err()
	if err != nil {
		fmt.Print(err)
	}
}

func main() {
	// Launch server with 'go run server.go'
	// Join with 'nc localhost 8080'

	// Take all the value of the map
	map_value, err := LoadWorld("world.json")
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

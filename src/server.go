package main

import (
	"bufio"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
)

// Player structure, with player datas.
type Player struct {
	name     string
	maxHP    int
	HP       int
	position string
	items    []string
	conn     net.Conn
	target   string
	status   string
}

// Server structure, with player map and mutex.
type Server struct {
	mutex      sync.Mutex
	players    map[string]*Player
	server_map World
	groups     map[string][]*Player
	enemies    map[string]*Enemy
	quests     map[string]string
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
	loc := s.server_map.Planets[p.position]
	loc.ItemList = append(loc.ItemList, p.items...)
	s.server_map.Planets[p.position] = loc
	delete(s.players, name)
	broadcastRoom(s, p.position, "EVT ROOM PRESENCE LEAVE "+p.name+"\n", p)
	broadcastStats(s)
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
			p := Player{name: arg, conn: conn, HP: 100, maxHP: 100, position: "loc.terra", status: "healthy", items: []string{}}
			if s.ft_addPlayer(&p) == false {
				conn.Write([]byte("ERR 201 NAME_IN_USE\n"))
				continue
			}
			player = &p
			conn.Write([]byte("OK connected\n"))
			s.mutex.Lock()
			broadcastRoom(s, player.position, "EVT ROOM PRESENCE ENTER "+player.name+"\n", player)
			broadcastStats(s)
			s.mutex.Unlock()
			continue
		}

		switch {
		// Command QUIT
		case command == "QUIT":
			conn.Write([]byte("OK bye\n"))
			return

		// Command WHO
		case command == "WHO":
			command_WHO(s, player)

		// Command STATUS
		case command == "STATUS":
			command_STATUS(s, player)

		// Command ATTACK
		case command == "ATTACK":
			command_ATTACK(s, player, arg)

			// Command MOVE
		case command == "MOVE":
			command_MOVE(s, player, arg)

		// Command INVENTORY
		case command == "INVENTORY":
			command_INVENTORY(s, player)

		// Command LOOK
		case command == "LOOK":
			command_LOOK(s, player)

		case command == "TAKE":
			command_TAKE(s, player, arg)

		// Command DROP
		case command == "DROP":
			command_DROP(s, player, arg)

		// Command TALK
		case command == "TALK":
			command_TALK(s, player, arg)

		// Command QUEST
		case command == "QUEST":
			command_QUEST(s, player, arg)

		// Command QUESTS
		case command == "QUESTS":
			command_QUESTS(s, player)

		// Command USE
		case command == "USE":
			command_USE(s, player, arg)

		// Command CHAT
		case command == "CHAT":
			command_CHAT(s, arg, player)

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

package main

import (
	"fmt"
	"net"
	"strings"
)

// Query total player count
func command_WHO(s *Server, conn net.Conn) {
	var player_list []string

	for key := range s.players {
		player_list = append(player_list, key)
	}
	output := fmt.Sprintf("OK players= %s\n", player_list)
	conn.Write([]byte(output))
}

// Send chat message to specified scope
func command_CHAT(s *Server, arg string, name string) {
	arg_lst := strings.Split(arg, " ")

	if len(arg_lst) > 1 {
		scope := strings.ToUpper(arg_lst[0])
		value := strings.Join(arg_lst[1:], " ")

		switch scope {
		case "GLOBAL":
			EVT_string := fmt.Sprintf("EVT GLOBAL CHAT %s %s\n", name, value)
			for key := range s.players {
				player := s.players[key]
				player.conn.Write([]byte(EVT_string))
			}
		case "ROOM":
			// AJOUTER CHAT ROOM
		case "GROUP":
			// AJOUTER CHAT GROUP
		default:
			s.players[name].conn.Write([]byte("ERR 407 INVALID_SCOPE\n"))
		}
	}
}

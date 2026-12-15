package main

import "strings"

func findItem(s *Server, list []string, name string) (string, bool) {
	for _, id := range list {
		item := s.server_map.Items[id]
		if strings.EqualFold(id, name) || strings.EqualFold(item.Name, name) {
			return id, true
		}
	}
	return "", false
}

func broadcastRoom(s *Server, position string, message string, except *Player) {
	for _, p := range s.players {
		if p.position == position && p != except {
			p.conn.Write([]byte(message))
		}
	}
}

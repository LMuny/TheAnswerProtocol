package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Query total player count
func command_WHO(s *Server, player *Player) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	var who_content struct {
		Room   []string `json:"room"`
		Server int      `json:"server"`
	}

	for key := range s.players {
		if s.players[key].position == player.position {
			who_content.Room = append(who_content.Room, s.players[key].name)
		}
	}

	who_content.Server = len(s.players)
	output, err := json.Marshal(who_content)
	if err != nil {
		fmt.Print(err)
	}
	player.conn.Write([]byte("OK " + string(output) + "\n"))
}

// Send chat message to specified scope
func command_CHAT(s *Server, arg string, player *Player) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	arg_lst := strings.Split(arg, " ")

	name := player.name
	if len(arg_lst) < 2 {
		player.conn.Write([]byte("ERR 101 BAD_ARGUMENTS - Must be CHAT <scope> <message>\n"))
		return
	}
	scope := strings.ToUpper(arg_lst[0])
	value := strings.Join(arg_lst[1:], " ")

	switch scope {
	case "GLOBAL":
		EVT_string := fmt.Sprintf("EVT GLOBAL CHAT %s %s\n", name, value)
		player.conn.Write([]byte("OK\n"))
		for key := range s.players {
			s.players[key].conn.Write([]byte(EVT_string))
		}
		return

	case "ROOM":
		EVT_string := fmt.Sprintf("EVT ROOM CHAT %s %s\n", name, value)
		player.conn.Write([]byte("OK\n"))
		for key := range s.players {
			if player.position == s.players[key].position {
				s.players[key].conn.Write([]byte(EVT_string))
			}
		}
		return

	case "GROUP":
		// check if the player is in a group
		found_player := false
		for key := range s.groups {
			if slices.Contains(s.groups[key], player) == true {
				found_player = true
			}
		}
		if found_player == false {
			player.conn.Write([]byte("ERR 401 NOT_IN_GROUP\n"))
			return
		}
		EVT_string := fmt.Sprintf("EVT GROUP CHAT %s %s\n", name, value)
		player.conn.Write([]byte("OK\n"))
		for key := range s.groups {
			if slices.Contains(s.groups[key], player) == true {
				for _, p := range s.groups[key] {
					p.conn.Write([]byte(EVT_string))
				}
				return
			}
		}

	default:
		player.conn.Write([]byte("ERR 407 INVALID_SCOPE\n"))
	}
}

// Create a group with the player's name
func command_GROUP_CREATE(s *Server, player *Player, arg []string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Check the group name
	if len(arg) < 3 {
		player.conn.Write([]byte("ERR 408 INVALID_GROUP_NAME\n"))
		return
	}
	group_name := strings.Join(arg[2:], " ")
	for key := range s.groups {
		if group_name == key {
			player.conn.Write([]byte("ERR 409 GROUP_NAME_NOT_AVAILABLE\n"))
			return
		}
	}

	// Check if the user is already in a group
	for key := range s.groups {
		for _, p := range s.groups[key] {
			if player == p {
				player.conn.Write([]byte("ERR 402 ALREADY_IN_GROUP\n"))
				return
			}
		}
	}
	s.groups[group_name] = append(s.groups[group_name], player)
	player.conn.Write([]byte("OK group=" + group_name + "\n"))
}

// Leave the player group
func command_GROUP_LEAVE(s *Server, player *Player) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for key := range s.groups {
		for i, p := range s.groups[key] {
			if p == player {
				s.groups[key] = slices.Delete(s.groups[key], i, i+1)

				// Delete the group if empty.
				if len(s.groups[key]) == 0 {
					delete(s.groups, key)
				} else {
					for _, p := range s.groups[key] {
						p.conn.Write([]byte("EVT GROUP LEAVE " + player.name + "\n"))
					}
				}
				player.conn.Write([]byte("OK\n"))
				return
			}
		}
	}
	player.conn.Write([]byte("ERR 401 NOT_IN_GROUP\n"))
}

// Send a group invitation message to a player
func command_GROUP_INVITE(s *Server, player *Player, arg []string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	group_name := ""
	// Check if the host are in a group.
	player_in_group := false
	for key := range s.groups {
		if slices.Contains(s.groups[key], player) == true {
			player_in_group = true
			group_name = key
		}
	}
	if player_in_group == false {
		player.conn.Write([]byte("ERR 401 NOT_IN_GROUP\n"))
		return
	}

	// Check if the args are correct.
	if len(arg) < 3 {
		player.conn.Write([]byte("ERR 101 BAD_ARGUMENTS - Must be GROUP INVITE <Player>\n"))
		return
	}
	invited_player_name := strings.Join(arg[2:], " ")

	// Check if the player exist
	for p_key := range s.players {
		if p_key == invited_player_name {
			// FAIRE EVT ICI
			s.players[invited_player_name].conn.Write([]byte("EVT GROUP INVITE " + group_name + "\n"))
			player.conn.Write([]byte("OK\n"))
			return
		}
	}
	player.conn.Write([]byte("ERR 404 PLAYER_NOT_FOUND\n"))
}

// Join a group via the name
func command_GROUP_JOIN(s *Server, player *Player, arg []string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Check if the player are in a group.
	for key := range s.groups {
		if slices.Contains(s.groups[key], player) == true {
			player.conn.Write([]byte("ERR 402 ALREADY_IN_GROUP\n"))
			return
		}
	}

	// Check if the args are correct.
	if len(arg) < 3 {
		player.conn.Write([]byte("ERR 101 BAD_ARGUMENTS - Must be GROUP JOIN <Group name>\n"))
		return
	}
	group_name := strings.Join(arg[2:], " ")

	// Check if the group exist, and send all events messages.
	for key := range s.groups {
		if key == group_name {
			for _, p := range s.groups[key] {
				p.conn.Write([]byte("EVT GROUP JOIN " + player.name + "\n"))
			}
			s.groups[key] = append(s.groups[key], player)
			player.conn.Write([]byte("OK group=" + group_name + "\n"))
			return
		}
	}
	player.conn.Write([]byte("ERR 404 GROUP_NOT_FOUND\n"))
}

// Show all the contents in the room
func command_LOOK(s *Server, player *Player) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// List all the players in the same room
	var players_list []string
	for key := range s.players {
		if s.players[key].position == player.position {
			players_list = append(players_list, s.players[key].name)
		}
	}

	type Room_Info struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Exits       any    `json:"exits"`
	}

	type Room_Global struct {
		Room    Room_Info `json:"room"`
		Players []string  `json:"players"`
		Items   []string  `json:"items"`
		NPCs    []string  `json:"npcs"`
	}

	room_value := s.server_map.Planets[player.position]
	exits := make(map[string]string)
	for direction, route := range room_value.Routes {
		exits[direction] = route.Destination
	}
	room_total := Room_Global{
		Room:    Room_Info{ID: player.position, Name: room_value.Name, Description: room_value.Description, Exits: exits},
		Players: players_list,
		Items:   append([]string{}, room_value.ItemList...),
		NPCs:    append([]string{}, room_value.NPCList...)}
	data, err := json.Marshal(room_total)

	if err != nil {
		fmt.Print(err)
	}
	player.conn.Write([]byte("OK " + string(data) + "\n"))

}

// Move the player
func command_MOVE(s *Server, player *Player, arg string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	direction := strings.ToLower(arg)
	location := s.server_map.Planets[player.position]
	route, ok := location.Routes[direction]
	if !ok {
		player.conn.Write([]byte("ERR 301 NO_EXIT\n"))
		return
	}
	old_position := player.position
	player.position = route.Destination
	player.conn.Write([]byte("OK room=" + player.position + "\n"))
	broadcastRoom(s, old_position, "EVT ROOM PRESENCE LEAVE "+player.name+"\n", player)
	broadcastRoom(s, player.position, "EVT ROOM PRESENCE ENTER "+player.name+"\n", player)
}

// Show the player's inventory
func command_INVENTORY(s *Server, player *Player) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	output, err := json.Marshal(player.items)
	if err != nil {
		fmt.Print(err)
	}
	player.conn.Write([]byte("OK " + string(output) + "\n"))
}

// Take an Item
func command_TAKE(s *Server, player *Player, arg string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	planet := s.server_map.Planets[player.position]
	id, ok := findItem(s, planet.ItemList, arg)
	if !ok || !s.server_map.Items[id].Obtainable {
		player.conn.Write([]byte("ERR 404 ITEM_NOT_FOUND\n"))
		return
	}
	i := slices.Index(planet.ItemList, id)
	planet.ItemList = slices.Delete(planet.ItemList, i, i+1)
	s.server_map.Planets[player.position] = planet

	player.items = append(player.items, id)
	player.conn.Write([]byte("OK taken=" + id + "\n"))
}

// Drop an Item
func command_DROP(s *Server, player *Player, arg string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	planet := s.server_map.Planets[player.position]
	id, ok := findItem(s, player.items, arg)
	if !ok {
		player.conn.Write([]byte("ERR 404 ITEM_NOT_IN_INVENTORY\n"))
		return
	}
	i := slices.Index(player.items, id)
	player.items = slices.Delete(player.items, i, i+1)
	planet.ItemList = append(planet.ItemList, id)
	s.server_map.Planets[player.position] = planet

	player.conn.Write([]byte("OK dropped=" + id + "\n"))
}

// Talk a default speech with a NPC
func command_TALK(s *Server, player *Player, arg string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for key := range s.server_map.NPCs {
		if strings.EqualFold(strings.ToLower(key), strings.ToLower(arg)) == true {
			if slices.Contains(s.server_map.Planets[player.position].NPCList, key) == true {
				if completeQuest(s, player, key) {
					player.conn.Write([]byte("OK " + s.server_map.NPCs[key].Speech["questDone"] + "\n"))
					return
				}
				player.conn.Write([]byte("OK " + s.server_map.NPCs[key].Speech["default"] + "\n"))
				return
			}
		}
	}
	player.conn.Write([]byte("ERR 404 NPC_NOT_FOUND\n"))
}

// Use an item from the inventory or a fixed item in the room
func command_USE(s *Server, player *Player, arg string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	id, fromInventory := findItem(s, player.items, arg)
	if !fromInventory {
		planet := s.server_map.Planets[player.position]
		var ok bool
		id, ok = findItem(s, planet.ItemList, arg)
		if !ok || s.server_map.Items[id].Obtainable {
			player.conn.Write([]byte("ERR 404 ITEM_NOT_FOUND\n"))
			return
		}
	}
	healed := false
	for _, effect := range s.server_map.Items[id].ItemEffect {
		if effect.Kind == "heal" {
			player.HP += effect.Value
			if player.HP > player.maxHP {
				player.HP = player.maxHP
			}
			healed = true
		}
	}
	if !healed {
		player.conn.Write([]byte("ERR 404 ITEM_NOT_FOUND\n"))
		return
	}
	if fromInventory {
		i := slices.Index(player.items, id)
		player.items = slices.Delete(player.items, i, i+1)
	}
	player.conn.Write([]byte("OK hp=" + strconv.Itoa(player.HP) + "\n"))
}

func command_QUEST(s *Server, player *Player, arg string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	npcID := ""
	for key := range s.server_map.NPCs {
		if strings.EqualFold(strings.ToLower(key), strings.ToLower(arg)) == true {
			if slices.Contains(s.server_map.Planets[player.position].NPCList, key) == true {
				npcID = key
				break
			}
		}
	}
	if npcID == "" {
		player.conn.Write([]byte("ERR 404 NPC_NOT_FOUND\n"))
		return
	}
	questID := ""
	for id, quest := range s.server_map.Quests {
		if quest.Giver == npcID {
			_, ok := s.quests[id]
			if !ok {
				questID = id
				break
			}
		}
	}
	if questID == "" {
		player.conn.Write([]byte("ERR 406 NO_QUEST_AVAILABLE\n"))
		return
	}
	s.quests[questID] = "active"

	var quest_content struct {
		ID          string `json:"quest_id"`
		Description string `json:"description"`
	}
	quest_content.ID = questID
	quest_content.Description = s.server_map.Quests[questID].Description
	output, err := json.Marshal(quest_content)
	if err != nil {
		fmt.Print(err)
	}
	player.conn.Write([]byte("OK " + string(output) + "\n"))
}

func completeQuest(s *Server, player *Player, npcID string) bool {
	for id, quest := range s.server_map.Quests {
		if quest.Target == npcID && s.quests[id] == "active" && slices.Contains(player.items, quest.Item) {
			i := slices.Index(player.items, quest.Item)
			player.items = slices.Delete(player.items, i, i+1)
			player.items = append(player.items, quest.Reward...)
			s.quests[id] = "completed"
			return true
		}
	}
	return false
}

func command_QUESTS(s *Server, player *Player) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	type quest_info struct {
		ID       string `json:"quest_id"`
		Status   string `json:"status"`
		Progress string `json:"progress,omitempty"`
	}

	quest_list := []quest_info{}

	for id, status := range s.quests {
		progress := ""
		if status == "active" {
			progress = "0/1"
			if slices.Contains(player.items, s.server_map.Quests[id].Item) {
				progress = "1/1"
			}
		}
		quest_list = append(quest_list, quest_info{ID: id, Status: status, Progress: progress})
	}

	output, err := json.Marshal(quest_list)
	if err != nil {
		fmt.Print(err)
	}
	player.conn.Write([]byte("OK " + string(output) + "\n"))
}

package main

import (
	"encoding/json"
	"slices"
	"strings"
)

type Enemy struct {
	HP        int
	alive     bool
	attackers []*Player
}

type StatusResponse struct {
	HP     int    `json:"hp"`
	MaxHP  int    `json:"max_hp"`
	Status string `json:"status"`
} // "pulls information of the player and stores it in a struct"

type AttackResponse struct {
	AttackerHP int `json:"attacker_hp"`
	TargetHP   int `json:"target_hp"`
	Damage     int `json:"damage"`
}

func weaponDamage(s *Server, player *Player) int {
	best := 5
	for _, id := range player.items {
		for _, effect := range s.server_map.Items[id].ItemEffect {
			if effect.Kind == "damage" && effect.Value > best {
				best = effect.Value
			}
		}
	}
	return best
}

func findNPC(s *Server, player *Player, name string) (string, bool) {
	loc := s.server_map.Planets[player.position]
	for _, id := range loc.NPCList {
		npc := s.server_map.NPCs[id]
		if strings.EqualFold(id, name) || strings.EqualFold(npc.Name, name) {
			return id, true
		}
	}
	return "", false
}

func command_STATUS(s *Server, player *Player) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	resp := StatusResponse{HP: player.HP, MaxHP: player.maxHP, Status: player.status}
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	player.conn.Write([]byte("OK " + string(data) + "\n"))
}

func command_ATTACK(s *Server, player *Player, arg string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	target, found := findNPC(s, player, arg)
	if !found {
		player.conn.Write([]byte("ERR 404 NPC_NOT_FOUND\n"))
		return
	}
	if s.server_map.NPCs[target].Role != "enemy" {
		player.conn.Write([]byte("ERR 405 NPC_NOT_HOSTILE\n"))
		return
	}
	enemy := s.enemies[target]
	if !enemy.alive {
		player.conn.Write([]byte("ERR 404 NPC_NOT_FOUND\n"))
		return
	}
	if player.target != "" && player.target != target {
		player.conn.Write([]byte("ERR 410 ALREADY_IN_COMBAT\n"))
		return
	}
	player.target = target
	player.status = "in_combat"
	if !slices.Contains(enemy.attackers, player) {
		enemy.attackers = append(enemy.attackers, player)
	}
	dmg := weaponDamage(s, player)
	enemy.HP -= dmg
	if enemy.HP <= 0 {
		for _, p := range enemy.attackers {
			p.target = ""
			p.status = "healthy"
		}
		enemy.attackers = nil
		enemy.alive = false
		enemy.HP = 0

		planet := s.server_map.Planets[player.position]
		i := slices.Index(planet.NPCList, target)
		if i != -1 {
			planet.NPCList = slices.Delete(planet.NPCList, i, i+1)
		}
		planet.ItemList = append(planet.ItemList, s.server_map.NPCs[target].Loot...)
		s.server_map.Planets[player.position] = planet
	} else {
		player.HP -= s.server_map.NPCs[target].Damages
	}
	// HP shown in the response: the real result of the hit, before any respawn
	shownHP := player.HP
	if player.HP <= 0 {
		shownHP = 0
		i := slices.Index(enemy.attackers, player)
		if i != -1 {
			enemy.attackers = slices.Delete(enemy.attackers, i, i+1)
		}
		if len(enemy.attackers) == 0 {
			enemy.HP = s.server_map.NPCs[target].HP
		}
		player.target = ""
		player.status = "healthy"
		old_position := player.position
		player.position = "loc.terra"
		player.HP = (player.maxHP / 4) * 3
		broadcastRoom(s, old_position, "EVT ROOM PRESENCE LEAVE "+player.name+"\n", player)
		broadcastRoom(s, player.position, "EVT ROOM PRESENCE ENTER "+player.name+"\n", player)
	}
	resp := AttackResponse{AttackerHP: shownHP, TargetHP: enemy.HP, Damage: dmg}
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	player.conn.Write([]byte("OK " + string(data) + "\n"))
}

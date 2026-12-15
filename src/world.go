package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Route struct {
	Destination string `json:"destination"`
	Method      string `json:"method"`
}

type Planet struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Routes      map[string]Route `json:"routes"`
	ItemList    []string         `json:"items"`
	NPCList     []string         `json:"NPCList"`
}

type Effect struct {
	Kind  string `json:"effectKind"`
	Value int    `json:"effectValue"`
}

type Item struct {
	Name        string   `json:"itemName"`
	Description string   `json:"itemDesc"`
	Obtainable  bool     `json:"obtainable"`
	ItemEffect  []Effect `json:"itemEffect"`
}

type NPC struct {
	Name        string            `json:"npcName"`
	Description string            `json:"npcDescription"`
	Role        string            `json:"npcRole"`
	Speech      map[string]string `json:"npcSpeech"`
	HP          int               `json:"npcHP"`
	Damages     int               `json:"npcDamages"`
	Loot        []string          `json:"npcLoot"`
}

type World struct {
	Planets map[string]Planet `json:"planets"`
	Items   map[string]Item   `json:"items"`
	NPCs    map[string]NPC    `json:"npcs"`
	Quests  map[string]Quest  `json:"quests"`
}

type Quest struct {
	Giver       string   `json:"questGiver"`
	Target      string   `json:"questTarget"`
	Description string   `json:"questDesc"`
	Item        string   `json:"questItem"`
	Reward      []string `json:"questReward"`
}

func LoadWorld(path string) (World, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return World{}, err
	}
	var world World
	err = json.Unmarshal(data, &world)
	if err != nil {
		return World{}, err
	}
	return world, err
}

func ValidateWorld(world World) error {
	seen := make(map[string]string)
	itemSeen := make(map[string]string) // obtainable item ID -> where it was first found
	for id, planet := range world.Planets {
		for dir, routes := range planet.Routes {
			_, ok := world.Planets[routes.Destination]
			if !ok {
				return fmt.Errorf("planet %s: the %s route leads to %s which doesnt exist", id, dir, routes.Destination)
			}
		}
		for _, name := range planet.ItemList {
			_, ok := world.Items[name]
			if !ok {
				return fmt.Errorf("planet %s: item %s doesn't exist", id, name)
			}
			if world.Items[name].Obtainable {
				if first, dup := itemSeen[name]; dup {
					return fmt.Errorf("planet %s: obtainable item %s is already placed on %s", id, name, first)
				}
				itemSeen[name] = "planet " + id
			}
		}
		for _, name := range planet.NPCList {
			_, ok := world.NPCs[name]
			if !ok {
				return fmt.Errorf("planet %s: npc %s doesn't exist", id, name)
			}
			if first, dup := seen[name]; dup {
				return fmt.Errorf("planet %s: npc %s is already placed on %s", id, name, first)
			}
			seen[name] = id
			if world.NPCs[name].Role == "enemy" {
				if !(world.NPCs[name].HP > 0) {
					return fmt.Errorf("planet %s: enemy npc %s has HP <= 0", id, name)
				}
				if !(world.NPCs[name].Damages > 0) {
					return fmt.Errorf("planet %s: enemy npc %s has Damages <= 0", id, name)
				}
				for _, loot := range world.NPCs[name].Loot {
					_, ok := world.Items[loot]
					if !ok {
						return fmt.Errorf("planet %s: enemy npc %s drops item %s which doesn't exist", id, name, loot)
					}
					if world.Items[loot].Obtainable {
						if first, dup := itemSeen[loot]; dup {
							return fmt.Errorf("planet %s: enemy npc %s drops item %s which is already placed on %s", id, name, loot, first)
						}
						itemSeen[loot] = "npc " + name
					}
				}
			}
			switch world.NPCs[name].Role {
			case "enemy":
				//valid role
			case "dialogue":
				//valid role
			case "questGiver":
				//valid role
			default:
				return fmt.Errorf("planet %s: npc %s has role %s which doesn't exist", id, name, world.NPCs[name].Role)
			}
		}
	}
	for id, quest := range world.Quests {
		if _, ok := world.NPCs[quest.Giver]; !ok {
			return fmt.Errorf("quest %s: giver %s doesn't exist", id, quest.Giver)
		}
		if _, ok := world.NPCs[quest.Target]; !ok {
			return fmt.Errorf("quest %s: target %s doesn't exist", id, quest.Target)
		}
		if _, ok := world.Items[quest.Item]; !ok {
			return fmt.Errorf("quest %s: item %s doesn't exist", id, quest.Item)
		}
		for _, reward := range quest.Reward {
			if _, ok := world.Items[reward]; !ok {
				return fmt.Errorf("quest %s: reward %s doesn't exist", id, reward)
			}
		}
	}
	return nil
}

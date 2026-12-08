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
}

type World struct {
	Planets map[string]Planet `json:"planets"`
	Items   map[string]Item   `json:"items"`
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
		}
	}
	return nil
}

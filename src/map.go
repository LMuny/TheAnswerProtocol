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

func LoadWorld(path string) (map[string]Planet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var planets map[string]Planet
	err = json.Unmarshal(data, &planets)
	if err != nil {
		return nil, err
	}
	return planets, err
}

func ValidateWorld(planets map[string]Planet) error {
	for id, planet := range planets {
		for dir, routes := range planet.Routes {
			_, ok := planets[routes.Destination]
			if !ok {
				return fmt.Errorf("planet %s: the %s route leads to %s which doesnt exist", id, dir, routes.Destination)
			}
		}
	}
	return nil
}

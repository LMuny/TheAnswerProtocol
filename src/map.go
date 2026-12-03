package main

import (
	"encoding/json"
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

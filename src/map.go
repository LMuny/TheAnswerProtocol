package main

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

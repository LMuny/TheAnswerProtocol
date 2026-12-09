package main

type Enemy struct {
	HP        int
	alive     bool
	attackers []*Player
}

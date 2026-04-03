package main

import (
	"time"
	"github.com/Oti254/pokedex/internal/pokeapi"
)

func main() {
	// Creates a new http client for the pokeapi
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeapiClient: pokeClient,
	}
	
	startRepl(cfg)
}

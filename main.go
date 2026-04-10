package main

import (
	"github.com/Oti254/pokedex/internal/pokeapi"
	"time"
)

func main() {
	// Creates a new http client for the pokeapi
	pokeClient := pokeapi.NewClient(5*time.Second, time.Minute*5)
	cfg := &config{
		caughtPokemon: map[string]pokeapi.Pokemon{},
		pokeapiClient: pokeClient,
	}

	startRepl(cfg)
}

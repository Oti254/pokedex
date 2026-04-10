package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must enter a pokemon name")
	}

	name := args[0]
	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}
	if val, exists := cfg.caughtPokemon[pokemon.Name]; exists {
		fmt.Printf("Name: %v\n", val.Name)
		fmt.Printf("Height: %v\n", val.Height)
		fmt.Printf("Weight: %v\n", val.Weight)
		fmt.Println("Stats:")
		for _, stat := range val.Stats {
			fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)

		}
		fmt.Println("Types:")
		for _, motionType := range val.Types {
			fmt.Printf("  -%v\n", motionType.Type.Name)
		}
		return nil
	}

	fmt.Println("you have not caught this pokemon")

	return nil
}

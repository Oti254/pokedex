package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Oti254/pokedex/internal/pokeapi"
)

type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	caughtPokemon    map[string]pokeapi.Pokemon
}

/**
* startRepl - a simple REPL
* @cfg: pointer to the config struct
*
* Return: Nothing
*
 */
func startRepl(cfg *config) {
	// Reads from os.Stdin
	reader := bufio.NewScanner(os.Stdin)
	// Starting an infinite loop
	for {
		fmt.Print("Pokedex > ")
		// Gets the users input as a string
		reader.Scan()

		// Cleaning the user input
		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		// Capturing the first word of the input
		commandName := words[0]

		// Registering multiple arguments
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		// Searching the map for the command entered
		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

/**
* cleanInput - split user input into words based on whitespace
* @text: user input string to be converted
*
* Return: []string
*
 */
func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

// Descriptions of the commands
type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

/**
* getCommands - returns a map of all the supported commands
*
* Return: map[string]cliCommand
*
 */
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},

		"catch": {
			name:        "catch <pokemon-name>",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},

		"explore": {
			name:        "explore <location-name>",
			description: "Explore a location",
			callback:    commandExplore,
		},

		"inspect": {
			name:        "inspect <pokemon-name>",
			description: "View details about a caught pokemon",
			callback:    commandInspect,
		},

		"pokedex": {
			name:        "pokedex",
			description: "See all the pokemon you've caught",
			callback:    commandPokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}

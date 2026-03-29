package main

import (
	"fmt"
	"os"
)

/**
* commandExit - callback for the exit command
*
* Return: error
*
*/
func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

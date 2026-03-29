package main

import (
	"bufio"
	"fmt"
	"os"
)


func main() {
	// A scanner that reads data from os.Stdin
	scanner := bufio.NewScanner(os.Stdin)

	for true {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		clean := cleanInput(input)
		fmt.Printf("Your command was: %v\n", clean[0])
	}
}

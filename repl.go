package main

import (
	"strings"
)

/**
* cleanInput - split users input into words based on whitespace
* @text - user input to be split
*
* Return: []string
*
*/
func cleanInput(text string) []string {
	var clean []string
	clean = strings.Fields(text)
	return clean
}

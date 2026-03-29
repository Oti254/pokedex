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
	text = strings.TrimSpace(text)
	clean = strings.Fields(strings.ToLower(text))
	return clean
}

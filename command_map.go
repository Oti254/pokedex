package main

import (
	"errors"
	"fmt"
)

/**
* commandMapf - callback command displaying the name of 20 location areas
* @cfg: pointer to the config struct
* 
* Return: error
*
*/
func commandMapf(cfg *config, args ...string) error {
	// Receives a struct of RespShallowLocations as a response
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	// Accesses the Next string pointer from the RespShallowLocations 
	cfg.nextLocationsURL = locationsResp.Next
	cfg.prevLocationsURL = locationsResp.Previous

	// Loops throught the slice of structs Results in RespShallowLocations
	// This therefore prints all the locations
	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

/**
* commandMapb - callback command navigating to the previous location
* @cfg: pointer to the config struct
* 
* Return: error
*
*/
func commandMapb(cfg *config, args ...string) error {
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	locationResp, err := cfg.pokeapiClient.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationResp.Next
	cfg.prevLocationsURL = locationResp.Previous

	for _, loc := range locationResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

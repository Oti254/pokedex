package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

/**
* ListLocations - lists all 20 locations in the map
* @c - the receiver from the client struct
* @pageURL - url for the pokeapi
*
* Return: RespShallowLocations - the locations response from the URL in a struct
* 	: error
*
*/
func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	// Concatanates the base URL with the location area path
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	// Using the cache instead of the requests
	if val, ok := c.cache.Get(url); ok {
		locationResp := RespShallowLocations{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return RespShallowLocations{}, err
		}

		return locationResp, nil
	}

	// Makes a get request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShallowLocations{}, err
	}

	// Hands over the request to the server and waits/receives the response
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()

	// Reads the body of the response and puts it into a slice of bytes
	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShallowLocations{}, err
	}

	// Sets the location response into an empty struct
	locationsResp := RespShallowLocations{}
	// Unmarshals the slice of bytes by referencing the RespShallowLocation struct structure
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, err
	}

	// Adding the entry to the cache
	c.cache.Add(url, dat)

	// Return the struct of locations
	return locationsResp, nil
}


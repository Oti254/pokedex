package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocation(locationName string) (Location, error) {
	// Concatanate the base URL with the location area and the location
	url := baseURL + "/location-area/" + locationName

	// Implementing caching
	if val, ok := c.cache.Get(url); ok {
		locationResp := Location{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return Location{}, err
		}
		return locationResp, nil
	}

	// Making a new request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()

	// Reading the slice of bytes
	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return Location{}, err
	}
	locationResp := Location{}
	err = json.Unmarshal(dat, &locationResp)
	if err != nil {
		return Location{}, err
	}

	// Adding the entry to the cache
	c.cache.Add(url, dat)

	return locationResp, nil
}

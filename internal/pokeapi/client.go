package pokeapi

import (
	"net/http"
	"time"
)

// Client - creates a new client
type Client struct {
	httpClient http.Client
}

/**
* NewClient - creates the instance of the http client
* @timeout - timeout duration set
*
* Return: Client struct
*
*/
func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

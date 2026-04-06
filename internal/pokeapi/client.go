package pokeapi

import (
	"net/http"
	"time"

	"github.com/Oti254/pokedex/internal/pokecache"
)

// Client - creates a new client
type Client struct {
	cache pokecache.Cache
	httpClient http.Client
}

/**
* NewClient - creates the instance of the http client
* @timeout - timeout duration set
*
* Return: Client struct
*
*/
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

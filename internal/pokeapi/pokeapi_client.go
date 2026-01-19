package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/akasappy1/pokedex-cli/internal/pokecache"
)

type LocResult struct {
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	List     []Location `json:"results"`
}

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type ExploreLocations struct {
	Name string              `json:"name"`
	List []PokemonEncounters `json:"pokemon_encounters"`
}

type PokemonEncounters struct {
	PokeRef PokeRef `json:"pokemon"`
}

type PokeRef struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Pokemon struct {
	Name           string      `json:"name"`
	BaseExperience int         `json:"base_experience"`
	Height         int         `json:"height"`
	Weight         int         `json:"weight"`
	Stats          []Stat      `json:"stats"`
	Types          []PTypeInfo `json:"types"`
}

type Stat struct {
	BaseStat int      `json:"base_stat"`
	StatInfo StatInfo `json:"stat"`
}

type PTypeInfo struct {
	Slot int      `json:"slot"`
	Type PokeType `json:"type"`
}

type PokeType struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type StatInfo struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(7 * time.Second),
	}
}

func (c *Client) GetLocList(url *string) (LocResult, error) {
	var data []byte
	var err error
	if val, ok := c.cache.Get(*url); !ok {
		res, err := c.httpClient.Get(*url)
		if err != nil {
			return LocResult{}, err
		}
		defer res.Body.Close()
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return LocResult{}, err
		}
		c.cache.Add(*url, data)
	} else {
		data = val
	}

	var result LocResult

	if err = json.Unmarshal(data, &result); err != nil {
		return LocResult{}, err
	}
	return result, nil
}

func (c *Client) GetPokeList(url string) (ExploreLocations, error) {
	var data []byte
	if val, ok := c.cache.Get(url); !ok {
		res, err := c.httpClient.Get(url)
		if err != nil {
			fmt.Printf("Error at GET request")
			return ExploreLocations{}, err
		}
		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			fmt.Printf("Error at read-in")
			return ExploreLocations{}, err
		}
		c.cache.Add(url, data)
	} else {
		data = val
	}

	var result ExploreLocations

	if err := json.Unmarshal(data, &result); err != nil {

		fmt.Printf("Error at unmarshal")
		return ExploreLocations{}, err
	}

	return result, nil
}

func (c *Client) GetPokeStats(url string) (Pokemon, error) {
	var data []byte
	if val, ok := c.cache.Get(url); !ok {
		res, err := c.httpClient.Get(url)
		if err != nil {
			return Pokemon{}, err
		}
		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return Pokemon{}, err
		}
		c.cache.Add(url, data)
	} else {
		data = val
	}

	var result Pokemon

	if err := json.Unmarshal(data, &result); err != nil {
		return Pokemon{}, nil
	}

	return result, nil
}

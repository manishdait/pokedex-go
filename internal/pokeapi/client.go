package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/manishdait/pokedex-go/internal/cache"
)

const baseUrl = "https://pokeapi.co/api/v2"

type Client struct {
	http http.Client
}

func NewClient() Client {
	return Client{
		http: http.Client{
			Timeout: time.Minute,
		},
	}
}

func (c *Client) GetPokemonByName(cache *cache.Cache, name string) (Pokemon, error) {
	requestUrl := baseUrl + "/pokemon/" + name

	data, ok := cache.Get(requestUrl)
	if ok {
	    pokemon := Pokemon{}
		json.Unmarshal(data, &pokemon)

		return pokemon, nil
	}

	resp, err := c.http.Get(requestUrl)

	if err != nil {
		return Pokemon{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Pokemon{}, fmt.Errorf("Invalid status code %d", resp.StatusCode);
	}

	pokemon := Pokemon{}
	err = json.NewDecoder(resp.Body).Decode(&pokemon)

	if err != nil {
		return Pokemon{}, err
	}

	data, err = json.Marshal(pokemon)
	if err != nil {
		return Pokemon{}, err
	}

	cache.Add(requestUrl, data)
	return pokemon, nil
}

func (c *Client) GetEvolutionChainById(cache *cache.Cache, id string) (EvolutionChain, error) {
	requestUrl := baseUrl + "/evolution-chain/" + id

	data, ok := cache.Get(requestUrl)
	if ok {
	    evolution := EvolutionChain{}
		json.Unmarshal(data, &evolution)

		return evolution, nil
	}
	
	resp, err := c.http.Get(requestUrl)
	if err != nil {
		return EvolutionChain{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return EvolutionChain{}, fmt.Errorf("Invalid status code %d", resp.StatusCode);
	}

	evolution := EvolutionChain{}
	err = json.NewDecoder(resp.Body).Decode(&evolution)

	if err != nil {
		return EvolutionChain{}, err
	}

	data, err = json.Marshal(evolution)
	if err != nil {
		return EvolutionChain{}, err
	}

	cache.Add(requestUrl, data)
	return evolution, nil
}

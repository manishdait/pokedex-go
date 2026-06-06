package internal

import (
	"github.com/manishdait/pokedex-go/internal/cache"
	"github.com/manishdait/pokedex-go/internal/pokeapi"
)

type Config struct {
	PokeClient pokeapi.Client
	Cache      cache.Cache
}

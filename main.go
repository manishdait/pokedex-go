package main

import (
	"fmt"
	"time"

	"github.com/manishdait/pokedex-go/internal"
	"github.com/manishdait/pokedex-go/internal/cache"
	"github.com/manishdait/pokedex-go/internal/pokeapi"
	"github.com/manishdait/pokedex-go/internal/repl"
)

func main() {
	fmt.Println("+-------------------------------------+")
	fmt.Println("|              POKEDEX-GO             |")
	fmt.Println("+-------------------------------------+")
	fmt.Println("\nType `help` to see available commands.")

	cfg := internal.Config{
		PokeClient: pokeapi.NewClient(),
		Cache:      cache.NewCache(time.Minute * 5),
	}

	repl.ReplLoop(&cfg)
}

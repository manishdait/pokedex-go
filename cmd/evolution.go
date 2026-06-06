package cmd

import (
	"fmt"
	"strings"

	"github.com/manishdait/pokedex-go/internal"
	"github.com/manishdait/pokedex-go/internal/pokeapi"
)

func Evolution(cfg *internal.Config, args []string) error {
	if len(args) < 2 {
		fmt.Println("Missing Pokémon name. Usage: evolution <id>")
		return nil
	}

	evolution, err := cfg.PokeClient.GetEvolutionChainById(&cfg.Cache, args[1])
	if err != nil {
		return err
	}

	fmt.Println("Evolution")
	fmt.Println("-----------------------------------")

	fmt.Println(strings.ToUpper(evolution.Chain.Species.Name))

	var current []pokeapi.Evolution = evolution.Chain.EvolvesTo
	for {
		if len(current) == 0 {
			fmt.Println()
			break
		}

		fmt.Printf("|\n")
		fmt.Printf("%s", strings.ToUpper(current[0].Species.Name))

		if (current[0].EvolutionDetails[0].MinLevel > 0) {
			fmt.Printf(" (Lv. %d)\n", current[0].EvolutionDetails[0].MinLevel)
		}

		current = current[0].EvolvesTo
	} 

	return nil
}

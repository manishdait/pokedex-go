package cmd

import (
	"fmt"
	"log"
	"strings"

	"github.com/manishdait/pokedex-go/internal"
)

func Search(cfg *internal.Config, args []string) error {
	if len(args) < 2 {
		fmt.Println("Missing Pokémon name. Usage: search <name/id>")
		return nil
	}

	pokemon, err := cfg.PokeClient.GetPokemonByName(&cfg.Cache, args[1])
	if err != nil {
		log.Fatal(err)
		return err
	}

	fmt.Printf("#%-4d %-20s\n", pokemon.ID, strings.ToUpper(pokemon.Name))
	fmt.Println("===================================")
	
	fmt.Printf("%-10s ", "Types:")
	for i, t := range pokemon.Types {
		fmt.Print(t.Type.Name)

		if i == len(pokemon.Types) - 1 {
			fmt.Println()
		} else {
			fmt.Print(" / ")
		}
	}
	
	fmt.Println()
	
	fmt.Printf("%-10s %d\n", "Height:", pokemon.Height)
	fmt.Printf("%-10s %d\n", "Weight:", pokemon.Weight)
	
	fmt.Println("\nBase Stats")
	fmt.Println("-----------------------------------")
	
	for _, stat := range pokemon.Stats {
		fmt.Printf("%-15s %3d\n",strings.ToUpper(stat.Stat.Name), stat.BaseStat)
	}

	fmt.Println("\nAbilities")
	fmt.Println("-----------------------------------")

	for _, ability := range pokemon.Abilities {
		fmt.Println(strings.ToUpper(ability.Ability.Name))
	}
	
	return nil
} 

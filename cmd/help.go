package cmd

import (
	"fmt"

	"github.com/manishdait/pokedex-go/internal"
)

func Help(cfg *internal.Config, args []string) error {
	fmt.Println("Available Commands")
	fmt.Printf("---------------------------------\n\n")

	for _, value := range GetAvailableCommands() {
		fmt.Printf("%-20s%s\n", value.Name, value.Description)
	}

	return nil
}

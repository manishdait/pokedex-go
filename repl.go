package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/manishdait/pokedex-go/cmd"
	"github.com/manishdait/pokedex-go/internal"
)

func replLoop(cfg *internal.Config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\npokedex> ")
		
		scanner.Scan()
		text := scanner.Text()
		
		cleanedText := cleanText(text)

		if len(cleanedText) == 0 {
			continue
		}

		commandName := cleanedText[0]
		command, ok := cmd.GetAvailableCommands()[commandName]

		if !ok {
			fmt.Printf("\nUnknown command: %s\nType 'help' to see available commands.\n", commandName)
			continue
		}

		fmt.Println()

		command.Callback(cfg, cleanedText)
	}
}

func cleanText(text string) []string {
	return strings.Fields(
		strings.ToLower(text),
	)
}

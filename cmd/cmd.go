package cmd

import "github.com/manishdait/pokedex-go/internal"

type Command struct {
	Name        string
	Description string
	Callback    func(*internal.Config, []string) error
}

func GetAvailableCommands() map[string]Command {
	return map[string]Command{
		"exit": {
			Name:        "exit",
			Description: "Exit Pokedex",
			Callback:    Exit,
		},
		"help": {
			Name:        "help",
			Description: "To see available commands",
			Callback:    Help,
		},
		"search": {
			Name:        "search <name/id>",
			Description: "Search Pokemon by name or id",
			Callback:    Search,
		},
		"evolution": {
			Name:        "evolution <id>",
			Description: "Show evolution chain",
			Callback:    Evolution,
		},
	}
}

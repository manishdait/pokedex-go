package cmd

import (
	"os"

	"github.com/manishdait/pokedex-go/internal"
)

func Exit(cfg *internal.Config, args []string) error {
	os.Exit(0)
	return nil
}

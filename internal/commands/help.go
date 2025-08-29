package commands

import (
	"fmt"
	"github.com/spiron09/pokedexcli/internal/types"
)

func CommandHelp(c *types.Config, params []string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for key, val := range GetCommands() {
		fmt.Printf("%s: %s\n", key, val.Description)
	}
	fmt.Println()
	return nil
}

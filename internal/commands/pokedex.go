package commands

import (
	"fmt"

	"github.com/spiron09/pokedexcli/internal/types"
)

func CommandPokedex(c *types.Config, params []string) error {
	if len(params) != 0 {
		return fmt.Errorf("Invalid Command")
	}

	fmt.Println("Your Pokedex:")

	for k := range *c.Pokedex {
		fmt.Printf(" - %s\n",k)
	}

	return nil
}
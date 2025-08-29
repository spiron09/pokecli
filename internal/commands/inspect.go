package commands

import (
	"fmt"

	"github.com/spiron09/pokedexcli/internal/types"
)



func CommandInspect(c *types.Config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("Please provide atleast one pokemon to inspect")
	}
	if len(params) > 1 {
		return fmt.Errorf("Can inspect only one pokemon at a time")
	}
	pokemonName := params[0]
	pokemonData, ok  := (*c.Pokedex)[pokemonName]

	if !ok {
		return fmt.Errorf("You have not caught that pokemon")
	} else {
		fmt.Println("Name:",pokemonName)
		fmt.Println("Height:",pokemonData.Height)
		fmt.Println("Weight:",pokemonData.Weight)
		fmt.Println("Status:")
		for _ , stat := range pokemonData.Stats {
			fmt.Printf(" - %v: %v\n",stat.Stat.Name,stat.BaseStat)
		}
		fmt.Println("Types:")
		for _ , t := range pokemonData.Types {
			fmt.Printf(" -%s\n",t.Type.Name)
		}
	}
	return nil
}
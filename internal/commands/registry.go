package commands 

import (
	"github.com/spiron09/pokedexcli/internal/types"
)

func GetCommands() map[string]types.CliCommand {

	var mp = map[string]types.CliCommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the pokedex",
			Callback:    CommandExit,
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Callback:    CommandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Displays 20 locations",
			Callback:    CommandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Displays the previous 20 locations",
			Callback:    CommandMapBack,
		},
		"explore": {
			Name: "explore",
			Description: "Displays the pokemons present in a location",
			Callback: CommandExplore,
		},
		"catch": {
			Name: "catch",
			Description: "Allows user to catch a pokemon",
			Callback: CommandCatch,
		},
		"inspect": {
			Name: "inspect",
			Description: "Shows information about a pokemon",
			Callback: CommandInspect,
		},
		"pokedex": {
			Name: "pokedex",
			Description: "Shows the list of pokemons present in pokedex",
			Callback: CommandPokedex,
		},
	}

	return mp
}

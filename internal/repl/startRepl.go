package repl

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/spiron09/pokedexcli/internal/commands"
	"github.com/spiron09/pokedexcli/internal/pokecache"
	"github.com/spiron09/pokedexcli/internal/types"
)
func StartRepl() {
	cfg := types.Config{
		Pokedex: &map[string]types.PokemonResp{},
		Cache: pokecache.NewCache(30*time.Second),
		Next: "",
		Previous: "",
	}
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := CleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		command, exists := commands.GetCommands()[commandName]
		if exists {
			err := command.Callback(&cfg,words[1:])
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}
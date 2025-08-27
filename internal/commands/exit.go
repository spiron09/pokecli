package commands

import (
	"fmt"
	"os"
	"github.com/spiron09/pokedexcli/internal/types"
)

func CommandExit(c* types.Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

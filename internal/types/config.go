package types
import (
	"github.com/spiron09/pokedexcli/internal/pokecache"
)
type Config struct {
	Pokedex *map[string]PokemonResp
	Cache *pokecache.Cache
	Previous string
	Next string
}
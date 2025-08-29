package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/spiron09/pokedexcli/internal/types"
)

func CommandExplore(c* types.Config, params []string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if len(params) == 0 {
		return fmt.Errorf("Please specify atleast one location")
	}
	if len(params) > 1 {
		return fmt.Errorf("Please specify only one location!")
	}
	url = url+params[0]
	//get from cache
	data , ok := c.Cache.Get(url)

	if !ok {
		//http call
		res,err := http.Get(url)
		if err != nil {
			log.Fatal(err)
		}

		body,err := io.ReadAll(res.Body)

		if res.StatusCode > 299 {
			log.Fatalf("Reponse failed with status code: %d and\nbody: %s\n",res.StatusCode,body)
		}
		if err != nil {
			log.Fatal(err)
		}

		c.Cache.Add(url,body)

		//decode the body
		decodedBody := types.SpecificLocationResp{}
		unmarshalerr := json.Unmarshal(body,&decodedBody)
		if unmarshalerr != nil {
			log.Fatal(unmarshalerr)
		}

		pokemonEncounters := decodedBody.PokemonEncounters
		fmt.Println("Found Pokemon:")
		for _, val := range pokemonEncounters {
			fmt.Printf(" - %s\n",val.Pokemon.Name)
		}

	} else {
		//decode the body
		decodedBody := types.SpecificLocationResp{}
		unmarshalerr := json.Unmarshal(data,&decodedBody)
		if unmarshalerr != nil {
			log.Fatal(unmarshalerr)
		}

		pokemonEncounters := decodedBody.PokemonEncounters

		fmt.Println("Found Pokemon:")
		for _, val := range pokemonEncounters {
			fmt.Printf(" - %s\n",val.Pokemon.Name)
		}
	}

	return  nil
}
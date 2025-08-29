package commands

import (
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"github.com/spiron09/pokedexcli/internal/types"
)
func CommandCatch(c* types.Config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("Please provide atelast one pokemon to catch")
	}
	if len(params) > 1 {
		return fmt.Errorf("You can catch only one pokemon at a time")
	}

	pokemonName := params[0]
	
	url := "https://pokeapi.co/api/v2/pokemon/"
	
	url += pokemonName
	data , ok := c.Cache.Get(url)

	if !ok {

		res,err := http.Get(url)

		if err != nil {
			return fmt.Errorf("%s", err.Error())
		}

		body , err := io.ReadAll(res.Body)

		if res.StatusCode > 299 {
			log.Fatalf("Reponse failed with status code: %d and\nbody: %s\n",res.StatusCode,body)
		}
		
		if err != nil {
			return fmt.Errorf("%s", err.Error())
		}

		c.Cache.Add(url,body)

		decodedBody, err := types.UnmarshalPokemonResp(body)

		if err != nil {
			return fmt.Errorf("%s",err.Error())
		}

		fmt.Printf("Throwing a Pokeball at %s...\n",pokemonName)
		multiplier := 40.0
		experience := decodedBody.BaseExperience
		
		chance := ((100/float64(experience))*(multiplier))

		if chance > 100 {
			chance = 95
		}
		if chance < 5 {
			chance = 10
		}

		roll := rand.IntN(100)+1

		// fmt.Println("Debug - experience : ",experience)
		// fmt.Println("Debug - chance : ",chance)
		// fmt.Println("Debug - roll : ",roll)
		if float64(roll) <= chance {
			//pokemon caught
			fmt.Printf("%s was caught!\n",pokemonName)
			fmt.Println("You may now inspect it with the inspect command.")
			(*c.Pokedex)[pokemonName] = decodedBody
			
		} else {
			fmt.Printf("%s escaped!\n",pokemonName)
		}

	} else {

		decodedBody, err := types.UnmarshalPokemonResp(data)

		if err != nil {
			return fmt.Errorf("%s",err.Error())
		}

		fmt.Printf("Throwing a Pokeball at %s...\n",pokemonName)
		multiplier := 40.0
		experience := decodedBody.BaseExperience
		
		chance := ((100/float64(experience))*(multiplier))

		if chance > 100 {
			chance = 95
		}
		if chance < 5 {
			chance = 10
		}

		roll := rand.IntN(100)+1

		// fmt.Println("Debug - experience : ",experience)
		// fmt.Println("Debug - chance : ",chance)
		// fmt.Println("Debug - roll : ",roll)
		if float64(roll) <= chance {
			//pokemon caught
			fmt.Printf("%s was caught!\n",pokemonName)
			(*c.Pokedex)[pokemonName] = decodedBody
			
		} else {
			fmt.Printf("%s escaped!\n",pokemonName)
		}
	}

	//http call 

	

	return nil
}
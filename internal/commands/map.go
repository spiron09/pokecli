package commands

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"fmt"
	"github.com/spiron09/pokedexcli/internal/types"
)

func CommandMap(c* types.Config) error {
	//first call
	if c.Next == "" {
		c.Next = "https://pokeapi.co/api/v2/location-area"
	}

	res,err := http.Get(c.Next)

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

	decodedBody := types.LocationAreaResp{}

	unmarshalerr := json.Unmarshal(body,&decodedBody)

	if unmarshalerr != nil {
		log.Fatal(unmarshalerr)
	}

	c.Previous = decodedBody.Previous
	c.Next = decodedBody.Next
	// fmt.Println("Body Prev: ",decodedBody.Previous)
	// fmt.Println("Next: ", c.Next)
	// fmt.Println("Prev: ", c.Previous)
	// fmt.Println()
	for _ , res := range decodedBody.Results {
		fmt.Println(res.Name)
	}

	return nil
}

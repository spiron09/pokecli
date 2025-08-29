package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"github.com/spiron09/pokedexcli/internal/types"
)

func CommandMap(c* types.Config,params []string) error {
	//first call
	if c.Next == "" {
		c.Next = "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"
	}
	// fmt.Println("Checking if the data exists in cache...")
	// fmt.Println("c.Next Value: ", c.Next)
	// c.Cache.Display()
	//update the cache here
	data , ok := c.Cache.Get(c.Next)

	if !ok {
		// fmt.Println("Not Present in Cache")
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

		c.Cache.Add(c.Next,body)

		c.Previous = decodedBody.Previous
		c.Next = decodedBody.Next

		for _ , res := range decodedBody.Results {
			fmt.Println(res.Name)
		}

		// c.Cache.Display()
	} else {
		// fmt.Println("Present in Cache")
		decodedBody := types.LocationAreaResp{}
		unmarshalerr := json.Unmarshal(data,&decodedBody)
		
		if unmarshalerr != nil {
			log.Fatal(unmarshalerr)
		}

		c.Previous = decodedBody.Previous
		c.Next = decodedBody.Next

		for _ , res := range decodedBody.Results {
			fmt.Println(res.Name)
		}
	}
	
	// fmt.Println("Body Prev: ",decodedBody.Previous)
	// fmt.Println("Next: ", c.Next)
	// fmt.Println("Prev: ", c.Previous)
	// fmt.Println()
	
	return nil
}

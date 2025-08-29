package commands

import (
	"encoding/json"
	"io"
	"fmt"
	"net/http"
	"log"
	"github.com/spiron09/pokedexcli/internal/types"
)

func CommandMapBack(c* types.Config,params []string) error {
	if c.Previous == "" {
		return fmt.Errorf("you're on the first page")
	}
	// fmt.Println("c.Previous Value: ", c.Previous)
	data , ok := c.Cache.Get(c.Previous)
	// c.Cache.Display()
	// fmt.Println("Value of ok: ", ok)
	if !ok {
		// fmt.Println("Not Present in Cache!")
		res,err := http.Get(c.Previous)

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

		//update cache here
		c.Next = c.Previous
		c.Previous = decodedBody.Previous

		// fmt.Println("Next: ", c.Next)
		// fmt.Println("Prev: ", c.Previous)
		// fmt.Println()
		
		for _ , res := range decodedBody.Results {
			fmt.Println(res.Name)
		}
	} else {
		// fmt.Println("fetching from cache!!")

		decodedBody := types.LocationAreaResp{}

		unmarshalerr := json.Unmarshal(data,&decodedBody)

		if unmarshalerr != nil {
			log.Fatal(unmarshalerr)
		}

		c.Next = c.Previous
		c.Previous = decodedBody.Previous

		for _ , res := range decodedBody.Results {
			fmt.Println(res.Name)
		}
	}
	

	return nil
}

package main

import (
	"fmt"
)

func commandExplore(cfg *config, areaName ...string) error {
	if len(areaName) != 1 {
		return fmt.Errorf("Please provide an area name or index\n")
	}
	areasResp, err := cfg.pokeapiClient.ListAreas(areaName[0])
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", areasResp.Name)
	fmt.Println("Found Pokemon:")
	for _, encounter := range areasResp.PokemonEncounters {
			pokemonName := encounter.Pokemon.Name
			fmt.Printf("- %s\n", string(pokemonName))
		}
	return nil
}

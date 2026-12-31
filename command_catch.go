package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("Please provide a valid pokemon name\n")
	}
	name := args[0]
	pokemonResp, err := cfg.pokeapiClient.ListPokemon(name)
	if err != nil {
		return err
	}
	if pokemonResp.Name == "" {
		return fmt.Errorf("Please provide a valid pokemon name\n")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonResp.Name)
	caught := rand.Intn(170) - pokemonResp.BaseExperience/4

	if caught > 0{
		fmt.Printf("%s was caught!\n", pokemonResp.Name)
		_, ok := cfg.caughtPokemon[pokemonResp.Name]
			if !ok {
				cfg.caughtPokemon[pokemonResp.Name] = pokemonResp
				fmt.Printf("Registered %s's info in the Pokedex.\n", pokemonResp.Name)
			} else {
				fmt.Printf("%s is already in Pokedex.\n", pokemonResp.Name)
		}
	} else {
		fmt.Printf("%s escaped!\n", pokemonResp.Name)
	}

	return nil
}

package main

import (
	"github.com/Douxx-star/pokedexcli/internal/pokeapi"
	"time"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, time.Minute*5)
	cfg := config{
		commands: getCommands(),
		pokeapiClient: pokeClient,
		caughtPokemon: map[string]pokeapi.PokemonResp{},
	}
	startRepl(&cfg)
}

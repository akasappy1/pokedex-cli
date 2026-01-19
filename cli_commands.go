package main

import (
	"fmt"
	"math/rand"
	"os"
	"slices"

	"github.com/akasappy1/pokedex-cli/internal/pokeapi"
)

type Config struct {
	PokeClient    pokeapi.Client
	Next          *string
	Previous      *string
	SeenLocations []string
	CaughtPokemon map[string]pokeapi.Pokemon
}

type cliCommand struct {
	Name        string
	Description string
	Config      Config
	Callback    func(cfg *Config, name string) error
}

func getCommands() (commands map[string]cliCommand) {

	commands = map[string]cliCommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Config:      Config{},
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Config:      Config{},
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Displays the name of the next 20 Pokemon Locations",
			Config:      Config{},
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Displays the name of the previous 20 Pokemon locations",
			Config:      Config{},
			Callback:    commandMapb,
		},
		"explore": {
			Name:        "explore",
			Description: "Provides a list of the Pokemon found at a specific location",
			Config:      Config{},
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "Attempts to catch the input Pokemon",
			Config:      Config{},
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Provides information about a previously caught Pokemon",
			Config:      Config{},
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "Lists the Pokemon you have already caught",
			Config:      Config{},
			Callback:    commandPokedex,
		},
	}

	return commands
}

func commandExit(cfg *Config, name string) error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, name string) error {
	info := ""
	commandList := getCommands()
	for _, c := range commandList {
		info += fmt.Sprintf("%s: %s\n", c.Name, c.Description)
	}
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n\n%s", info)
	return nil
}

func commandMap(cfg *Config, name string) error {
	if cfg.Next == nil {
		start := "https://pokeapi.co/api/v2/location-area/"
		cfg.Next = &start
	}
	result, err := cfg.PokeClient.GetLocList(cfg.Next)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		return err
	}
	for _, loc := range result.List {
		fmt.Println(loc.Name)
		cfg.SeenLocations = append(cfg.SeenLocations, loc.Name)
	}
	cfg.Next = result.Next
	cfg.Previous = result.Previous
	return nil
}

func commandMapb(cfg *Config, name string) error {
	if cfg.Previous == nil {
		fmt.Printf("you're on the first page\n")
		return nil
	}
	result, err := cfg.PokeClient.GetLocList(cfg.Previous)
	if err != nil {
		fmt.Printf("Error: %s", err)
		return err
	}
	for _, loc := range result.List {
		fmt.Println(loc.Name)
	}
	cfg.Next = result.Next
	cfg.Previous = result.Previous
	return nil
}

func commandExplore(cfg *Config, location string) error {
	baseURL := "https://pokeapi.co/api/v2/location-area/"
	fullURL := baseURL + location + "/"
	result, err := cfg.PokeClient.GetPokeList(fullURL)
	if err != nil {
		if !slices.Contains(cfg.SeenLocations, location) {
			fmt.Printf("Error (you may want to doulbe-check your input): %s", err)
			return err
		}
		fmt.Printf("Error: %s", err)
		return err
	}

	for _, pe := range result.List {
		fmt.Println(pe.PokeRef.Name)
	}

	return nil
}

func commandCatch(cfg *Config, pokemon string) error {
	baseURL := "https://pokeapi.co/api/v2/pokemon/"
	fullURL := baseURL + pokemon + "/"
	result, err := cfg.PokeClient.GetPokeStats(fullURL)
	if err != nil {
		fmt.Println(err)
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", result.Name)
	chance := rand.Intn(99)
	var challenge int
	if result.BaseExperience/3 <= 20 {
		challenge = 20
	} else if result.BaseExperience/3 >= 80 {
		challenge = 80
	} else {
		challenge = result.BaseExperience / 3
	}
	if chance > challenge {
		fmt.Printf("You caught %s!\n", result.Name)
		cfg.CaughtPokemon[result.Name] = result
	} else {
		fmt.Printf("%s escaped!\n", result.Name)
	}
	return nil
}

func commandInspect(cfg *Config, pokemon string) error {
	if p, ok := cfg.CaughtPokemon[pokemon]; ok {
		fmt.Printf("Name: %s\n", p.Name)
		fmt.Printf("Height: %d\n", p.Height)
		fmt.Printf("Weight: %d\n", p.Weight)
		fmt.Printf("Stats: \n")
		for _, s := range p.Stats {
			fmt.Printf("    -%s: %d\n", s.StatInfo.Name, s.BaseStat)
		}
		fmt.Printf("Types: \n")
		for _, t := range p.Types {
			fmt.Printf("    -%s\n", t.Type.Name)
		}
	} else {
		fmt.Printf("You haven't caught a %s yet. Catch one to learn more!\n", pokemon)
	}
	return nil
}

func commandPokedex(cfg *Config, name string) error {
	fmt.Printf("Your Pokedex: \n")
	for name := range cfg.CaughtPokemon {
		fmt.Printf("   -%s\n", name)
	}
	return nil
}

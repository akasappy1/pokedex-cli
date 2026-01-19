package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/akasappy1/pokedex-cli/internal/pokeapi"
)

func main() {

	timeout := 7 * time.Second

	client := pokeapi.NewClient(timeout)

	caughtMap := make(map[string]pokeapi.Pokemon)

	config := Config{
		PokeClient:    client,
		CaughtPokemon: caughtMap,
	}
	cfg := &config

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		cleaned := cleanInput(userInput)
		cleanedCommand := cleaned[0]
		cleanedArg := ""
		if len(cleaned) > 1 {
			for i, input := range cleaned {
				word := string(input)
				if i == 1 {
					cleanedArg += fmt.Sprintf("%s", word)
				} else if i > 1 {
					cleanedArg += fmt.Sprintf("-%s", word)
				}
			}
		}
		// fmt.Print(cleanedArg)
		commands := getCommands()
		if command, ok := commands[cleanedCommand]; ok {
			command.Callback(cfg, cleanedArg)
		}

	}

	// func commandExit() error {
	// 	fmt.Printf("Closing the Pokedex...Goodbye!")
	// 	os.Exit(0)
	// }

	// func commandHelp() error {
	// info := ""
	// for _, c := range commands {
	// 	info += fmt.Sprintf("%s\n", c.description)
	// }
	// fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n\n%s", info)
	// }

}

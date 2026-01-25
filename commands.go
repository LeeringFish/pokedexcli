package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/LeeringFish/pokedexcli/internal/apiclient"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func getCommands(c *config) map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback: func() error {
				return commandExit(c)
			},
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback: func() error {
				return commandHelp(c)
			},
		},
		"map": {
			name:        "map",
			description: "Displays the next 20 locations",
			callback: func() error {
				return commandMap(c)
			},
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 locations",
			callback: func() error {
				return commandMapb(c)
			},
		},
	}
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")

	for name, command := range getCommands(c) {
		fmt.Printf("%s: %s\n", name, command.description)
	}

	return nil
}

func commandMap(c *config) error {
	// get locations
	locations, nextURL, previousURL := apiclient.GetLocationPage(c.next)
	if locations == nil {
		return errors.New("error retrieving locations")
	}

	// print locations
	for _, location := range locations {
		fmt.Println(location)
	}

	if nextURL == "" {
		c.next = nil
	} else {
		c.next = &nextURL
	}

	if previousURL == "" {
		c.previous = nil
	} else {
		c.previous = &previousURL
	}

	return nil
}

func commandMapb(c *config) error {
	if c.previous == nil {
		fmt.Println("You're on the first page")
		return nil
	}

	locations, nextURL, previousURL := apiclient.GetLocationPage(c.previous)
	if locations == nil {
		return errors.New("error retrieving locations")
	}

	for _, location := range locations {
		fmt.Println(location)
	}

	if nextURL == "" {
		c.next = nil
	} else {
		c.next = &nextURL
	}

	if previousURL == "" {
		c.previous = nil
	} else {
		c.previous = &previousURL
	}

	return nil
}

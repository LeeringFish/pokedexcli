package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/LeeringFish/pokedexcli/internal/apiclient"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	replConfig := config{next: &apiclient.FirstLocationURL}
	cmds := getCommands(&replConfig)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		line := cleanInput(scanner.Text())
		if len(line) == 0 {
			continue
		}

		command, exists := cmds[line[0]]
		if exists {
			err := command.callback()
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}

	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

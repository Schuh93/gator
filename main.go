package main

import (
	"log"
	"os"

	"github.com/Schuh93/gator/internal/config"
)

type state struct {
	config *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
		os.Exit(1)
	}
	programState := &state{
		config: &cfg,
	}

	cmds := commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
		os.Exit(1)
	}
	commandName := os.Args[1]
	arguments := os.Args[2:]

	cmd := command{
		Name: commandName,
		Args: arguments,
	}

	if err := cmds.run(programState, cmd); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}

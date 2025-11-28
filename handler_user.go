package main

import (
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	if err := s.config.SetUser(cmd.Args[0]); err != nil {
		return err
	}
	fmt.Println("user has been set")

	return nil
}

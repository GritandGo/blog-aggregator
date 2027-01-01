package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/GritandGo/blog-aggregator/internal/config"
	"github.com/GritandGo/blog-aggregator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	dbURL := cfg.DbURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	queries := database.New(db)

	s := state{
		cfg: &cfg,
		db:  queries,
	}

	commandRegistry := commands{
		handlers: make(map[string]func(*state, command) error),
	}

	commandRegistry.register("login", handlerLogin)
	commandRegistry.register("register", handlerRegister)
	commandRegistry.register("reset", handlerDeleteUsers)
	commandRegistry.register("users", handlerGetUsers)

	userInput := os.Args
	if len(userInput) < 2 {
		fmt.Fprintln(os.Stderr, "Please enter a command after program name")
		os.Exit(1)
	}

	c := command{
		name: userInput[1],
		args: userInput[2:],
	}

	err = commandRegistry.run(&s, c)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

}

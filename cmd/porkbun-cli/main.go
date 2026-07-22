package main

import (
	"log"

	"github.com/redjax/go-porkbun/internal/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		log.Fatal(err)
	}
}

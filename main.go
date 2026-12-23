package main

import (
	"log"

	"github.com/radayka/go_final_project/pkg/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

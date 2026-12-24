package main

import (
	"log"
	"os"

	"github.com/radayka/go_final_project/pkg/db"
	"github.com/radayka/go_final_project/pkg/server"
)

const defaultDBFile = "scheduler.db"

func main() {
	dbFile := os.Getenv("TODO_DBFILE")

	if dbFile == "" {
		dbFile = defaultDBFile
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	defer db.Close()

	log.Printf("Database initialized: %s", dbFile)

	if err := server.Run(); err != nil {
		log.Printf("Server error: %v", err)
	}
}

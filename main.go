package main

import (
	"log"
	"net/http"
	"os"
)

const defaultPort = "7540"
const webDir = "./web"

func main() {
	port := os.Getenv("TODO_PORT")

	if port == "" {
		port = defaultPort
	}

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("Server started at http://localhost:%s", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

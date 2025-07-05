package main

import (
	"go-movies-crud/config"
	"go-movies-crud/routes"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	config.Connect()

	r := mux.NewRouter()
	routes.MovieRoute(r)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

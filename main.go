package main

import (
	"fmt"
	"lifecycle/handlers"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Home")
	}).Methods("GET")

	r.HandleFunc("/todos", handlers.UserCollectionHandler).Methods("GET", "POST")

	r.HandleFunc("/todos/{id}", handlers.ItemHandler).Methods("GET", "PUT", "DELETE")

	fmt.Println("Server is Running")

	http.ListenAndServe(":8080", r)
}

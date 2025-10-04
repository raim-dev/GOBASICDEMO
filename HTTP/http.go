package main

import (
	"log"
	"net/http"
)

func main() {

	//Roater := http.NewServeMux()
	//router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	//	w.Write([]byte("Hello, World!"))
	//})

	//route := http.NewServeMux()
	http.HandleFunc("/", home)
	http.HandleFunc("/users", users)

	// Start the HTTP server
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, World!"))
}
func users(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("List of users!"))
}

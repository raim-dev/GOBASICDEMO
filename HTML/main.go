package main

import (
	"fmt"
	"log"
	"net/http"
	"text/template"
)

type User struct {
	Name  string
	Email string
}

var templates *template.Template

func main() {

	templates = template.Must(template.ParseGlob("*.html"))

	//route := http.NewServeMux()
	http.HandleFunc("/", home)

	// Start the HTTP server
	fmt.Print("Starting server on :8080\n")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func home(w http.ResponseWriter, r *http.Request) {

	u := User{Name: "Raimundo", Email: "rai@gmail.com"}

	err := templates.ExecuteTemplate(w, "index.html", u)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

}

package main

import (
	"basic-crud/services"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	//create router
	router := mux.NewRouter()

	// PST /users - create user
	router.HandleFunc("/users", services.CreateUserHandler).Methods(http.MethodPost)
	// GET /users - get all users
	router.HandleFunc("/users", services.GetAllUsersHandler).Methods(http.MethodGet)
	// GET /users/{id} - get user by id
	router.HandleFunc("/users/{id}", services.GetUserByIDHandler).Methods(http.MethodGet)
	// PUT /users/{id} - update user by id
	router.HandleFunc("/users/{id}", services.UpdateUserHandler).Methods(http.MethodPut)
	// DELETE /users/{id} - delete user by id
	router.HandleFunc("/users/{id}", services.DeleteUserHandler).Methods(http.MethodDelete)

	//start server
	fmt.Println("Server started at :8080")
	http.ListenAndServe(":8080", router)

}

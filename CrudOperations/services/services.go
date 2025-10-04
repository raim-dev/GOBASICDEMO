package services

import (
	"basic-crud/banco"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// create user struct
type user struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// create user handler
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	//read request body
	userRequest, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	//parse json
	var user user
	if err := json.Unmarshal(userRequest, &user); err != nil {
		http.Error(w, "Error parsing JSON", http.StatusBadRequest)
		return
	}
	//connect to database
	db, err := banco.Connection()
	if err != nil {
		http.Error(w, "Database connection err", http.StatusInternalServerError)
		return
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			http.Error(w, "Error closing database connection", http.StatusInternalServerError)
		}
	}(db)

	//call create table function
	if err := banco.CreateTable(db); err != nil {
		http.Error(w, "Error creating table", http.StatusInternalServerError)
		return
	}

	// prepare statement
	statement, err := db.Prepare("INSERT INTO users (name, email) VALUES (?, ?)")
	if err != nil {
		http.Error(w, "Error preparing statement", http.StatusInternalServerError)
		return
	}
	defer func(statement *sql.Stmt) {
		err := statement.Close()
		if err != nil {
			http.Error(w, "Error closing statement", http.StatusInternalServerError)
		}
	}(statement)

	// execute statement
	result, err := statement.Exec(user.Name, user.Email)
	if err != nil {
		http.Error(w, "Error executing statement", http.StatusInternalServerError)
		return
	}

	//respond to client with success message and userID
	userId, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Error getting last insert ID", http.StatusInternalServerError)
		return
	}

	// respond to client
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte("User created with ID: " + strconv.FormatInt(userId, 10)))

}

// GetAllUsersHandler get all users handler
func GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	//connect to database
	db, err := banco.Connection()
	if err != nil {
		http.Error(w, "Database connection err", http.StatusInternalServerError)
		return
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			http.Error(w, "Error closing database connection", http.StatusInternalServerError)
		}
	}(db)

	// query all users
	rows, err := db.Query("SELECT id, name, email FROM users")
	if err != nil {
		http.Error(w, "Error querying users", http.StatusInternalServerError)
		return
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			http.Error(w, "Error closing rows", http.StatusInternalServerError)
		}
	}(rows)

	var users []user
	for rows.Next() {
		var usr user
		if err := rows.Scan(&usr.Id, &usr.Name, &usr.Email); err != nil {
			http.Error(w, "Error scanning user", http.StatusInternalServerError)
			return
		}
		users = append(users, usr)
	}

	// convert users to json
	usersJson, err := json.Marshal(users)
	if err != nil {
		http.Error(w, "Error converting users to JSON", http.StatusInternalServerError)
		return
	}

	// respond to client
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(usersJson)
}

// GetUserByIDHandler get user by id handler
func GetUserByIDHandler(w http.ResponseWriter, r *http.Request) {
	//get id from url
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	//connect to database
	db, err := banco.Connection()
	if err != nil {
		http.Error(w, "Database connection err", http.StatusInternalServerError)
		return
	}
	defer func(db *sql.DB) {
		_ = db.Close()
	}(db)

	// query user by id
	var usr user
	err = db.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id).Scan(&usr.Id, &usr.Name, &usr.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
		} else {
			http.Error(w, "Error querying user", http.StatusInternalServerError)
		}
		return
	}

	// convert user to json
	userJson, err := json.Marshal(usr)
	if err != nil {
		http.Error(w, "Error converting user to JSON", http.StatusInternalServerError)
		return
	}

	// respond to client
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(userJson)
}

// UpdateUserHandler update user handler
func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	//get id from url
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	//read request body
	userRequest, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	//parse json
	var user user
	if err := json.Unmarshal(userRequest, &user); err != nil {
		http.Error(w, "Error parsing JSON", http.StatusBadRequest)
		return
	}

	//connect to database
	db, err := banco.Connection()
	if err != nil {
		http.Error(w, "Database connection err", http.StatusInternalServerError)
		return
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			http.Error(w, "Error closing database connection", http.StatusInternalServerError)
		}
	}(db)

	// prepare statement
	statement, err := db.Prepare("UPDATE users SET name = ?, email = ? WHERE id = ?")
	if err != nil {
		http.Error(w, "Error preparing statement", http.StatusInternalServerError)
		return
	}
	defer func(statement *sql.Stmt) {
		err := statement.Close()
		if err != nil {
			http.Error(w, "Error closing statement", http.StatusInternalServerError)
		}
	}(statement)

	// execute statement
	_, err = statement.Exec(user.Name, user.Email, id)
	if err != nil {
		http.Error(w, "Error executing statement", http.StatusInternalServerError)
		return
	}

	// respond to client
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("User updated successfully"))
}

// DeleteUserHandler delete user handler
func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	//get id from url
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	//connect to database
	db, err := banco.Connection()
	if err != nil {
		http.Error(w, "Database connection err", http.StatusInternalServerError)
		return
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			http.Error(w, "Error closing database connection", http.StatusInternalServerError)
		}
	}(db)

	// prepare statement
	statement, err := db.Prepare("DELETE FROM users WHERE id = ?")
	if err != nil {
		http.Error(w, "Error preparing statement", http.StatusInternalServerError)
		return
	}
	defer func(statement *sql.Stmt) {
		err := statement.Close()
		if err != nil {
			http.Error(w, "Error closing statement", http.StatusInternalServerError)
		}
	}(statement)

	// execute statement
	result, err := statement.Exec(id)
	if err != nil {
		http.Error(w, "Error executing statement", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "Error getting rows affected", http.StatusInternalServerError)
		return
	}
	if rowsAffected == 0 {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// respond to client
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("User deleted successfully"))
}

package banco

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

// open connection to the database
func Connection() (*sql.DB, error) {
	driverName := "sqlite3"
	db, error := sql.Open(driverName, "./example.db")
	if error != nil {
		return nil, error
	}

	if error = db.Ping(); error != nil {
		return nil, error
	}

	return db, nil

}

// create table
func CreateTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE
	);
	`
	_, err := db.Exec(query)
	return err
}

// insert user
func InsertUser(db *sql.DB, name, email string) (int64, error) {
	query := `INSERT INTO users (name, email) VALUES (?, ?)`
	result, err := db.Exec(query, name, email)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// get user by id
func GetUserByID(db *sql.DB, id int64) (string, string, error) {
	query := `SELECT name, email FROM users WHERE id = ?`
	var name, email string
	err := db.QueryRow(query, id).Scan(&name, &email)
	if err != nil {
		return "", "", err
	}
	return name, email, nil
}

// update user
func UpdateUser(db *sql.DB, id int64, name, email string) error {
	query := `UPDATE users SET name = ?, email = ? WHERE id = ?`
	_, err := db.Exec(query, name, email, id)
	return err
}

// delete user
func DeleteUser(db *sql.DB, id int64) error {
	query := `DELETE FROM users WHERE id = ?`
	_, err := db.Exec(query, id)
	return err
}

// list all users
func listUsers(db *sql.DB) ([]map[string]interface{}, error) {
	query := `SELECT id, name, email FROM users`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var id int64
		var name, email string
		if err := rows.Scan(&id, &name, &email); err != nil {
			return nil, err
		}
		user := map[string]interface{}{
			"id":    id,
			"name":  name,
			"email": email,
		}
		users = append(users, user)
	}
	return users, nil
}

package database

import (
	"database/sql"
	"main/models"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() error {
	var err error
	DB, err = sql.Open("sqlite", "./auth.db")
	if err != nil {
		return err
	}

	query := `
    CREATE TABLE IF NOT EXISTS users (
        uid TEXT PRIMARY KEY,
        username TEXT UNIQUE NOT NULL,
        display_name TEXT,
        age INTEGER,
        password_hash TEXT NOT NULL
    );`

	_, err = DB.Exec(query)
	return err
}

func CreateUser(user models.User) error {
	query := `INSERT INTO users (uid, username, display_name, age, password_hash) VALUES (?, ?, ?, ?, ?)`
	_, err := DB.Exec(query, user.UID, user.UserName, user.DisplayName, user.Age, user.PasswordHash)
	return err
}

func GetUserByUsername(username string) (models.User, error) {
	var user models.User
	query := `SELECT uid, username, display_name, age, password_hash FROM users WHERE username = ?`

	err := DB.QueryRow(query, username).Scan(
		&user.UID,
		&user.UserName,
		&user.DisplayName,
		&user.Age,
		&user.PasswordHash,
	)
	return user, err
}

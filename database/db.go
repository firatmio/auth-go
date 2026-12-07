package database

import (
	"context"
	"database/sql"
	"os"
	"time"

	"github.com/firatmio/auth-go/models"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() error {
	var err error
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./auth.db"
	}

	DB, err = sql.Open("sqlite", dbPath+"?_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}

	query := `
	PRAGMA foreign_keys = ON;

    CREATE TABLE IF NOT EXISTS users (
        uid TEXT PRIMARY KEY,
        username TEXT UNIQUE NOT NULL,
        display_name TEXT,
        age INTEGER,
        password_hash TEXT NOT NULL
    );
	
	CREATE TABLE IF NOT EXISTS refresh_tokens (
    	token TEXT PRIMARY KEY,
    	username TEXT NOT NULL,
    	expires_at DATETIME NOT NULL,
    	FOREIGN KEY (username) REFERENCES users(username) ON DELETE CASCADE
	);`

	_, err = DB.Exec(query)
	return err
}

func DeleteExpiredRefreshTokens() (int64, error) {
	query := `DELETE FROM refresh_tokens WHERE expires_at < ?`

	res, err := DB.Exec(query, time.Now().UTC())
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

func StartTokenCleanupWorker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			DeleteExpiredRefreshTokens()
		case <-ctx.Done():
			return
		}
	}
}

func SaveRefreshToken(token, username string, expiresAt time.Time) error {
	query := `INSERT INTO refresh_tokens (token, username, expires_at) VALUES (?, ?, ?)`
	_, err := DB.Exec(query, token, username, expiresAt.UTC())
	return err
}

func GetRefreshToken(token string) (string, time.Time, error) {
	var r models.RefreshToken
	query := `SELECT username, expires_at FROM refresh_tokens WHERE token = ?`
	err := DB.QueryRow(query, token).Scan(
		&r.Username,
		&r.ExpiresAt,
	)
	return r.Username, r.ExpiresAt, err
}

func DeleteRefreshToken(token string) error {
	query := `DELETE FROM refresh_tokens WHERE token = ?`
	_, err := DB.Exec(query, token)
	return err
}

func DeleteAllUserRefreshToken(username string) error { // o kullanıcı için tüm refresh tokenları siler
	query := `DELETE FROM refresh_tokens WHERE username = ?`
	_, err := DB.Exec(query, username)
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

func UpdateUserProfile(username string, displayName string, age int) error {
	query := `UPDATE users SET display_name = ?, age = ? WHERE username = ?`
	_, err := DB.Exec(query, displayName, age, username)
	return err
}

func UpdateUserPassword(username string, newPasswordHash string) error {
	query := `UPDATE users SET password_hash = ? WHERE username = ?`
	_, err := DB.Exec(query, newPasswordHash, username)
	return err
}

func DeleteUser(username string) error {
	query := `DELETE FROM users WHERE username = ?`
	_, err := DB.Exec(query, username)
	return err
}

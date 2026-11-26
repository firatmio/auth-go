package models

import "golang.org/x/crypto/bcrypt"

type contextKey string

const UserContextKey contextKey = "username"

type User struct {
	UID          string `json:"uid"`
	UserName     string `json:"username"`
	DisplayName  string `json:"display_name"`
	Age          int    `json:"age"`
	PasswordHash string `json:"-"`
}

type AuthRequest struct {
	UserName    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name,omitempty"`
	Age         int    `json:"age,omitempty"`
}

var Users = make(map[string]User)

func (u *User) CheckPassword(plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(plainPassword))
	return err == nil
}

func NewUser(uid, userName, displayName string, plainPassword string, age int) (User, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}

	return User{
		UID:          uid,
		UserName:     userName,
		DisplayName:  displayName,
		Age:          age,
		PasswordHash: string(hashedBytes),
	}, nil
}

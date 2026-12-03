package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)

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

type UpdateProfileRequest struct {
	DisplayName *string `json:"display_name"`
	Age         *int    `json:"age"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type DeleteAccountRequest struct {
	Password string `json:"password"`
}

type RefreshToken struct {
	Username  string    `json:"username"`
	ExpiresAt time.Time `json:"expires_at"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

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

func (u *User) SetPassword(newPassword string) error {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hashedBytes)
	return nil
}

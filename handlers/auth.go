package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"main/database"
	"main/models"
	"net/http"
)

var Sessions = make(map[string]string)

func generateRandomID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) { // /register
	if r.Method != http.MethodPost {
		http.Error(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	var req models.AuthRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.UserName == "" || req.Password == "" || req.Age == 0 {
		http.Error(w, "Tüm alanlar zorunludur", http.StatusBadRequest)
		return
	}

	if req.Age < 18 {
		http.Error(w, "Yaşınızın 18 veya büyük olması gerekmektedir.", http.StatusBadRequest)
		return
	}

	if req.DisplayName == "" {
		req.DisplayName = req.UserName
	}

	_, err = database.GetUserByUsername(req.UserName)
	if err == nil {
		http.Error(w, "Bu kullanıcı adı zaten kullanılıyor", http.StatusConflict)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Veritabanı hatası", http.StatusInternalServerError)
		return
	}

	userID, err := generateRandomID()

	if err != nil {
		http.Error(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	user, err := models.NewUser(userID, req.UserName, req.DisplayName, req.Password, req.Age)
	if err != nil {
		http.Error(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	err = database.CreateUser(user)

	if err != nil {
		http.Error(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) { // /login
	if r.Method != http.MethodPost {
		http.Error(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	var req models.AuthRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.UserName == "" || req.Password == "" {
		http.Error(w, "Tüm alanlar zorunludur", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByUsername(req.UserName)

	if err != nil || !user.CheckPassword(req.Password) {
		http.Error(w, "Kullanıcı adı veya şifre hatalı", http.StatusUnauthorized) // hangi hata türü gelmeli bilmiyorum
		return
	}

	sessionID, err := generateRandomID()

	if err != nil {
		http.Error(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	Sessions[sessionID] = user.UserName

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   3600,
	})

	w.WriteHeader(http.StatusOK)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err == nil {
		delete(Sessions, cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	w.WriteHeader(http.StatusOK)

}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Sadece GET metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		http.Error(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	user, err := database.GetUserByUsername(username)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Kullanıcı bulunamadı", http.StatusNotFound)
			return
		}
		http.Error(w, "Veritabanı hatası", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

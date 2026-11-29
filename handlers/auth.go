package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"main/database"
	"main/models"
	"main/utils"
	"net/http"
)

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

	token, err := utils.GenerateJWT(user.UserName)

	if err != nil {
		http.Error(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "jwt",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   3600,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token": token,
	})
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "jwt",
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

func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "Sadece PATCH metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		http.Error(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.DisplayName == nil && req.Age == nil {
		http.Error(w, "Güncellenecek en az bir alan gönderilmelidir", http.StatusBadRequest)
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

	if req.DisplayName != nil {
		if *req.DisplayName == "" {
			http.Error(w, "Görünen ad boş olamaz", http.StatusBadRequest)
			return
		}
		user.DisplayName = *req.DisplayName
	}

	if req.Age != nil {
		if *req.Age < 18 {
			http.Error(w, "Yaşınız 18'den küçük olamaz", http.StatusBadRequest)
			return
		}
		user.Age = *req.Age
	}

	if err := database.UpdateUserProfile(user.UserName, user.DisplayName, user.Age); err != nil {
		http.Error(w, "Profil güncellenemedi", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func ChangePasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Sadece PATCH metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		http.Error(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	var req models.ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.NewPassword == "" || req.OldPassword == "" {
		http.Error(w, "Şifreler boş olamaz", http.StatusBadRequest)
		return
	} else if req.NewPassword == req.OldPassword {
		http.Error(w, "Eski şifre ile yeni şifre aynı olamaz", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByUsername(username)
	if err != nil {
		http.Error(w, "Bir hata oluştu", http.StatusInternalServerError)
		return
	}

	if user.CheckPassword(req.OldPassword) {
		if err := user.SetPassword(req.NewPassword); err != nil {
			http.Error(w, "Şifre işlenirken hata oluştu", http.StatusBadRequest)
			return
		}
		if err := database.UpdateUserPassword(username, user.PasswordHash); err != nil {
			http.Error(w, "Bir hata oluştu", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "Mevcut şifreyi yanlış girdiniz", http.StatusUnauthorized)
	}

}

func DeleteAccountHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Sadece PATCH metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		http.Error(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	var req models.DeleteAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.Password == "" {
		http.Error(w, "Şifre boş bırakılamaz", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByUsername(username)
	if err != nil {
		http.Error(w, "Bir hata oluştu", http.StatusInternalServerError)
		return
	}

	if user.CheckPassword(req.Password) {
		if err := database.DeleteUser(username); err != nil {
			http.Error(w, "Hesap silinirken bir hata oluştu", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "jwt",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})

		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "Şifreyi doğru girdiğinizden emin olun", http.StatusUnauthorized)
		return
	}
}

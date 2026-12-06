package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/firatmio/auth-go/database"
	"github.com/firatmio/auth-go/models"
	"github.com/firatmio/auth-go/utils"
)

func generateRandomID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func VerifyHandler(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		utils.WriteError(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	user, err := database.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, "Kullanıcı bulunamadı", http.StatusUnauthorized)
			return
		}
		utils.WriteError(w, "Veritabanı hatası", http.StatusInternalServerError)
		return
	}

	w.Header().Set("X-User-ID", user.UID)
	w.Header().Set("X-Username", user.UserName)

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"valid":    true,
		"uid":      user.UID,
		"username": user.UserName,
	}, "Token geçerli")
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) { // /register
	if r.Method != http.MethodPost {
		utils.WriteError(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	var req models.AuthRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.WriteError(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.UserName == "" || req.Password == "" || req.Age == 0 {
		utils.WriteError(w, "Tüm alanlar zorunludur", http.StatusBadRequest)
		return
	}

	if req.Age < 18 {
		utils.WriteError(w, "Yaşınızın 18 veya büyük olması gerekmektedir.", http.StatusBadRequest)
		return
	}

	if req.DisplayName == "" {
		req.DisplayName = req.UserName
	}

	_, err = database.GetUserByUsername(req.UserName)
	if err == nil {
		utils.WriteError(w, "Bu kullanıcı adı zaten kullanılıyor", http.StatusConflict)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		utils.WriteError(w, "Veritabanı hatası", http.StatusInternalServerError)
		return
	}

	userID, err := generateRandomID()

	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	user, err := models.NewUser(userID, req.UserName, req.DisplayName, req.Password, req.Age)
	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	err = database.CreateUser(user)

	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) { // /login
	if r.Method != http.MethodPost {
		utils.WriteError(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	var req models.AuthRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.WriteError(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.UserName == "" || req.Password == "" {
		utils.WriteError(w, "Tüm alanlar zorunludur", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByUsername(req.UserName)

	if err != nil || !user.CheckPassword(req.Password) {
		utils.WriteError(w, "Kullanıcı adı veya şifre hatalı", http.StatusUnauthorized) // hangi hata türü gelmeli bilmiyorum
		return
	}

	accessToken, err := utils.GenerateJWT(user.UserName) // önceden direkt `token` idi adı sadece değişti aynı değeri iki kez ayrı ayrı tanımlamamak için burda birleştirdim.
	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}
	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}
	expiresAt := time.Now().UTC().Add(7 * 24 * time.Hour) // 7 gün

	err = database.SaveRefreshToken(refreshToken, user.UserName, expiresAt)

	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	isProd := os.Getenv("ENV") == "production"

	http.SetCookie(w, &http.Cookie{
		Name:     "jwt",
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   900, // 15 dakika
		Secure:   isProd,
		Expires:  time.Now().Add(15 * time.Minute),
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/refresh",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   604800, // 7 gün,
		Secure:   isProd,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	utils.WriteJSON(w, http.StatusOK, models.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, "Giriş başarılı")
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	var refreshToken string

	var req models.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.RefreshToken != "" {
		refreshToken = req.RefreshToken
	}
	defer r.Body.Close()

	if refreshToken == "" {
		if cookie, err := r.Cookie("refresh_token"); err == nil {
			refreshToken = cookie.Value
		}
	}

	if refreshToken != "" {
		if err := database.DeleteRefreshToken(refreshToken); err != nil {
			utils.WriteError(w, "Oturum sonlandırılamadı", http.StatusInternalServerError)
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "jwt",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/refresh",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	utils.WriteJSON(w, http.StatusOK, nil, "İşlem başarılı")
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.WriteError(w, "Sadece GET metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		utils.WriteError(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	user, err := database.GetUserByUsername(username)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, "Kullanıcı bulunamadı", http.StatusNotFound)
			return
		}
		utils.WriteError(w, "Veritabanı hatası", http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, models.User{
		UID:         user.UID,
		UserName:    user.UserName,
		DisplayName: user.DisplayName,
		Age:         user.Age,
	}, "")
}

func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		utils.WriteError(w, "Sadece PATCH metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		utils.WriteError(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.DisplayName == nil && req.Age == nil {
		utils.WriteError(w, "Güncellenecek en az bir alan gönderilmelidir", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, "Kullanıcı bulunamadı", http.StatusNotFound)
			return
		}
		utils.WriteError(w, "Veritabanı hatası", http.StatusInternalServerError)
		return
	}

	if req.DisplayName != nil {
		if *req.DisplayName == "" {
			utils.WriteError(w, "Görünen ad boş olamaz", http.StatusBadRequest)
			return
		}
		user.DisplayName = *req.DisplayName
	}

	if req.Age != nil {
		if *req.Age < 18 {
			utils.WriteError(w, "Yaşınız 18'den küçük olamaz", http.StatusBadRequest)
			return
		}
		user.Age = *req.Age
	}

	if err := database.UpdateUserProfile(user.UserName, user.DisplayName, user.Age); err != nil {
		utils.WriteError(w, "Profil güncellenemedi", http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, models.User{
		UID:         user.UID,
		UserName:    user.UserName,
		DisplayName: user.DisplayName,
		Age:         user.Age,
	}, "")
}

func ChangePasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		utils.WriteError(w, "Sadece PATCH metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		utils.WriteError(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	var req models.ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.NewPassword == "" || req.OldPassword == "" {
		utils.WriteError(w, "Şifreler boş olamaz", http.StatusBadRequest)
		return
	} else if req.NewPassword == req.OldPassword {
		utils.WriteError(w, "Eski şifre ile yeni şifre aynı olamaz", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByUsername(username)
	if err != nil {
		utils.WriteError(w, "Bir hata oluştu", http.StatusInternalServerError)
		return
	}

	if user.CheckPassword(req.OldPassword) {
		if err := user.SetPassword(req.NewPassword); err != nil {
			utils.WriteError(w, "Şifre işlenirken hata oluştu", http.StatusBadRequest)
			return
		}
		if err := database.UpdateUserPassword(username, user.PasswordHash); err != nil {
			utils.WriteError(w, "Bir hata oluştu", http.StatusInternalServerError)
			return
		}

		database.DeleteAllUserRefreshToken(user.UserName)

		utils.WriteJSON(w, http.StatusOK, nil, "İşlem başarılı")
	} else {
		utils.WriteError(w, "Mevcut şifreyi yanlış girdiniz", http.StatusUnauthorized)
	}

}

func DeleteAccountHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		utils.WriteError(w, "Sadece PATCH metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	username, ok := r.Context().Value(models.UserContextKey).(string)
	if !ok {
		utils.WriteError(w, "Kullanıcı bilgisi alınamadı", http.StatusInternalServerError)
		return
	}

	var req models.DeleteAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.Password == "" {
		utils.WriteError(w, "Şifre boş bırakılamaz", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByUsername(username)
	if err != nil {
		utils.WriteError(w, "Bir hata oluştu", http.StatusInternalServerError)
		return
	}

	if user.CheckPassword(req.Password) {
		if err := database.DeleteUser(username); err != nil {
			utils.WriteError(w, "Hesap silinirken bir hata oluştu", http.StatusInternalServerError)
			return
		}

		err := database.DeleteAllUserRefreshToken(username)
		if err != nil {
			utils.WriteError(w, "Bir sorun oluştu", http.StatusInternalServerError)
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

		http.SetCookie(w, &http.Cookie{
			Name:     "refresh_token",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})

		utils.WriteJSON(w, http.StatusOK, nil, "İşlem başarılı")
	} else {
		utils.WriteError(w, "Şifreyi doğru girdiğinizden emin olun", http.StatusUnauthorized)
		return
	}
}

func RefreshHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.WriteError(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
		return
	}

	var req models.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, "Geçersiz JSON formatı", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.RefreshToken == "" {
		utils.WriteError(w, "Token bulunamadı", http.StatusBadRequest) // hata türü
		return
	}

	username, expiresAt, err := database.GetRefreshToken(req.RefreshToken)
	if err != nil {
		utils.WriteError(w, "Oturum bulunamadı", http.StatusUnauthorized)
		return
	}

	if time.Now().UTC().After(expiresAt) {
		database.DeleteRefreshToken(req.RefreshToken)
		utils.WriteError(w, "Oturum süresi doldu", http.StatusUnauthorized)
		return
	}

	err = database.DeleteRefreshToken(req.RefreshToken)
	if err != nil {
		utils.WriteError(w, "Bir sorun oluştu", http.StatusInternalServerError)
		return
	}

	accessToken, err := utils.GenerateJWT(username)
	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}
	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	expiresAt = time.Now().UTC().Add(7 * 24 * time.Hour) // 7 gün

	err = database.SaveRefreshToken(refreshToken, username, expiresAt)

	if err != nil {
		utils.WriteError(w, "Bir hata meydana geldi", http.StatusInternalServerError)
		return
	}

	isProd := os.Getenv("ENV") == "production"

	http.SetCookie(w, &http.Cookie{
		Name:     "jwt",
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   900, // 15 dakika
		Secure:   isProd,
		Expires:  time.Now().Add(15 * time.Minute),
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/refresh",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   604800, // 7 gün,
		Secure:   isProd,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	utils.WriteJSON(w, http.StatusOK, models.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, "Oturum yenilendi")
}

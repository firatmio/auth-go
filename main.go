package main

import (
	"fmt"
	"log"
	"github.com/firatmio/auth-go/database"
	"github.com/firatmio/auth-go/handlers"
	"github.com/firatmio/auth-go/middleware"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Uyarı: .env dosyası bulunamadı, sistem ortam değişkenleri kullanılacak.")
	}

	if err := database.InitDB(); err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // varsayılan
	}

	http.HandleFunc("POST /register", handlers.RegisterHandler)
	http.HandleFunc("POST /login", handlers.LoginHandler)
	http.HandleFunc("GET /profile", middleware.AuthMiddleware(handlers.ProfileHandler))
	http.HandleFunc("PATCH /profile", middleware.AuthMiddleware(handlers.UpdateProfileHandler))
	http.HandleFunc("POST /logout", middleware.AuthMiddleware(handlers.LogoutHandler))
	http.HandleFunc("PUT /change-password", middleware.AuthMiddleware(handlers.ChangePasswordHandler))
	http.HandleFunc("DELETE /account", middleware.AuthMiddleware(handlers.DeleteAccountHandler))
	http.HandleFunc("POST /refresh", handlers.RefreshHandler)
	http.HandleFunc("GET /verify", middleware.AuthMiddleware(handlers.VerifyHandler))

	fmt.Printf("Sunucu :%v portunda çalışıyor...", port)
	log.Fatal(http.ListenAndServe(":"+port, middleware.CORSMiddleware(http.DefaultServeMux)))
}

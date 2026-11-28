package main

import (
	"fmt"
	"log"
	"main/database"
	"main/handlers"
	"main/middleware"
	"net/http"
)

func main() {
	if err := database.InitDB(); err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/profile", middleware.AuthMiddleware(handlers.ProfileHandler))
	http.HandleFunc("/logout", middleware.AuthMiddleware(handlers.LogoutHandler))

	fmt.Println("Sunucu :8080 portunda çalışıyor...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

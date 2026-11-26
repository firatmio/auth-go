package main

import (
	"fmt"
	"log"
	"main/handlers"
	"main/middleware"
	"net/http"
)

func main() {
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/profile", middleware.AuthMiddleware(handlers.ProfileHandler))

	fmt.Println("Sunucu :8080 portunda çalışıyor...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

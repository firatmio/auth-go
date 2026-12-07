package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/firatmio/auth-go/database"
	"github.com/firatmio/auth-go/handlers"
	"github.com/firatmio/auth-go/middleware"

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
		port = "8080"
	}

	generalLimiter := middleware.NewRateLimiter(60, time.Minute)
	authLimiter := middleware.NewRateLimiter(5, time.Minute)

	authRateLimit := middleware.RateLimitMiddleware(authLimiter)
	generalRateLimit := middleware.RateLimitMiddleware(generalLimiter)

	mux := http.NewServeMux()

	mux.Handle("POST /register", authRateLimit(http.HandlerFunc(handlers.RegisterHandler)))
	mux.Handle("POST /login", authRateLimit(http.HandlerFunc(handlers.LoginHandler)))
	mux.Handle("POST /refresh", authRateLimit(http.HandlerFunc(handlers.RefreshHandler)))

	mux.HandleFunc("GET /profile", middleware.AuthMiddleware(handlers.ProfileHandler))
	mux.HandleFunc("PATCH /profile", middleware.AuthMiddleware(handlers.UpdateProfileHandler))
	mux.HandleFunc("POST /logout", middleware.AuthMiddleware(handlers.LogoutHandler))
	mux.HandleFunc("PUT /change-password", middleware.AuthMiddleware(handlers.ChangePasswordHandler))
	mux.HandleFunc("DELETE /account", middleware.AuthMiddleware(handlers.DeleteAccountHandler))
	mux.HandleFunc("GET /verify", middleware.AuthMiddleware(handlers.VerifyHandler))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      middleware.CORSMiddleware(generalRateLimit(mux)),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	workerCtx, stopWorkers := context.WithCancel(context.Background())

	var workerWg sync.WaitGroup

	workerWg.Add(1)
	go func() {
		defer workerWg.Done()
		database.StartTokenCleanupWorker(workerCtx, time.Hour)
	}()

	workerWg.Add(1)
	go func() {
		defer workerWg.Done()
		generalLimiter.StartCleanup(workerCtx, time.Minute)
	}()

	workerWg.Add(1)
	go func() {
		defer workerWg.Done()
		authLimiter.StartCleanup(workerCtx, time.Minute)
	}()

	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Sunucu :%s portunda çalışıyor...", port)

		if err := srv.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case sig := <-quit:
		log.Printf("Kapatma sinyali alındı: %v", sig)

	case err := <-serverErr:
		log.Printf("Sunucu başlatılamadı veya durdu: %v", err)
	}

	stopWorkers()

	workerWg.Wait()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Sunucu kontrollü kapatılamadı: %v", err)

		if closeErr := srv.Close(); closeErr != nil {
			log.Printf("Sunucu zorla kapatılamadı: %v", closeErr)
		}
	}

	if err := database.DB.Close(); err != nil {
		log.Printf("Veritabanı kapatılamadı: %v", err)
	}

	log.Println("Sunucu başarıyla kapatıldı.")
}

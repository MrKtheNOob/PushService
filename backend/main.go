package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"pushservice/controllers"
	"pushservice/middlewares"
	"pushservice/repositories"
	"pushservice/services"
	"strings"

	"github.com/joho/godotenv"
)

func setupRoutes(mux *http.ServeMux) {
	databasePath := os.Getenv("DB_PATH")
	if databasePath == "" {
		databasePath = "./pushservice.db"
		if os.Getenv("VERCEL") == "1" {
			databasePath = "/tmp/pushservice.db"
		}
	}
	db, err := OpenDB(databasePath)
	if err != nil {
		panic(err)
	}

	subscriptionRepo := repositories.NewSubscriptionRepository(db)
	subscriptionController := controllers.NewSubscriptionController(subscriptionRepo)
	userRepo := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepo, os.Getenv("JWT_SECRET"))
	authController := controllers.NewAuthController(authService)
	requireAuth := middlewares.RequireAuth(authService)
	pushClient := &services.PushClient{
		PublicKey:  os.Getenv("VAPID_PUBLIC_KEY"),
		PrivateKey: os.Getenv("VAPID_PRIVATE_KEY"),
		Subject:    os.Getenv("VAPID_SUBJECT"),
	}
	notificationService := services.NewNotificationService(pushClient)
	notificationController := controllers.NewNotificationController(notificationService)

	subscriptionHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			subscriptionController.Subscribe(w, r)
		case http.MethodDelete:
			subscriptionController.Unsubscribe(w, r)
		default:
			w.Header().Set("Allow", "POST, DELETE")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.Handle("/api/v1/subscription", requireAuth(subscriptionHandler))
	mux.Handle("/api/v1/notification/send", requireAuth(http.HandlerFunc(notificationController.SendNotification)))
	mux.HandleFunc("/api/v1/auth/register", authController.Register)
	mux.HandleFunc("/api/v1/auth/login", authController.Login)
	mux.HandleFunc("/api/v1/auth/validate", authController.Validate)
	mux.HandleFunc("/api/v1/auth/logout", authController.Logout)
}

func main() {
	godotenv.Load()
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	mux := http.NewServeMux()
	setupRoutes(mux)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	origins := strings.Split(os.Getenv("CORS_ORIGINS"), ",")
	if len(origins) == 1 && origins[0] == "" {
		origins = []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
			"https://frontend-six-gilt-64.vercel.app",
		}
	}
	handler := middlewares.CorsMiddleware(origins)(mux)
	fmt.Printf("Push service is listening on port %s\n", port)
	if err := http.ListenAndServe(":"+port, middlewares.Logging(handler)); err != nil {
		log.Fatal(err)
	}
}

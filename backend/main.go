package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"pushservice/controllers"
	"pushservice/repositories"
	"pushservice/services"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func corsMiddleware(origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			for _, allowedOrigin := range origins {
				if origin == allowedOrigin {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Access-Control-Allow-Methods", "POST, DELETE, OPTIONS")
					w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
					w.Header().Set("Vary", "Origin")
					break
				}
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type responseStatusWriter struct {
	http.ResponseWriter
	status int
}

func (w *responseStatusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		loggedWriter := &responseStatusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(loggedWriter, r)
		log.Printf("request method=%s path=%s status=%d duration=%s", r.Method, r.URL.Path, loggedWriter.status, time.Since(started).Round(time.Millisecond))
	})
}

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
	pushClient := &services.PushClient{
		PublicKey:  os.Getenv("VAPID_PUBLIC_KEY"),
		PrivateKey: os.Getenv("VAPID_PRIVATE_KEY"),
		Subject:    os.Getenv("VAPID_SUBJECT"),
	}
	notificationService := services.NewNotificationService(pushClient)
	notificationController := controllers.NewNotificationController(notificationService)

	mux.HandleFunc("/api/v1/subscription", func(w http.ResponseWriter, r *http.Request) {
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
	mux.HandleFunc("/api/v1/notification/send", notificationController.SendNotification)
}

func main() {
	godotenv.Load()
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
	handler := corsMiddleware(origins)(mux)
	fmt.Printf("Push service is listening on port %s\n", port)
	if err := http.ListenAndServe(":"+port, requestLogger(handler)); err != nil {
		log.Fatal(err)
	}
}

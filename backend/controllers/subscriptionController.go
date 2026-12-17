package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"pushservice/models"
	"pushservice/repositories"
)

type subscriptionController struct {
	subscriptionRepo *repositories.SubscriptionRepository
}

func NewSubscriptionController(subscriptionRepo *repositories.SubscriptionRepository) *subscriptionController {
	return &subscriptionController{
		subscriptionRepo: subscriptionRepo,
	}
}

func (sc *subscriptionController) Subscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data := json.NewDecoder(r.Body)
	var sub models.Subscription
	err := data.Decode(&sub)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if sub.Endpoint == "" || sub.Keys.P256dh == "" || sub.Keys.Auth == "" {
		http.Error(w, "endpoint and subscription keys are required", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	// Store or update the subscription in the database
	err = sc.subscriptionRepo.Upsert(ctx, sub)
	if err != nil {
		log.Printf("store subscription failed: %v", err)
		http.Error(w, "Failed to store subscription", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (sc *subscriptionController) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		Endpoint string `json:"endpoint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Endpoint == "" {
		http.Error(w, "endpoint is required", http.StatusBadRequest)
		return
	}
	if err := sc.subscriptionRepo.Delete(r.Context(), request.Endpoint); err != nil {
		log.Printf("delete subscription failed: %v", err)
		http.Error(w, "Failed to delete subscription", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

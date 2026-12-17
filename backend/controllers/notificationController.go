package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"pushservice/models"
	"pushservice/services"
)

type notificationController struct {
	notificationService *services.NotificationService
}

func NewNotificationController(notificationService *services.NotificationService) *notificationController {
	return &notificationController{notificationService: notificationService}
}

type NotificationRequest struct {
	Subscription models.Subscription `json:"subscription"`
	Payload      models.Notification `json:"payload"`
}

func (nc *notificationController) SendNotification(w http.ResponseWriter, r *http.Request) {
	var req NotificationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if req.Subscription.Endpoint == "" || req.Subscription.Keys.P256dh == "" || req.Subscription.Keys.Auth == "" {
		http.Error(w, "subscription endpoint and keys are required", http.StatusBadRequest)
		return
	}

	err = nc.notificationService.SendTo(req.Subscription, req.Payload)
	if err != nil {
		log.Printf("send notification failed: %v", err)
		http.Error(w, "Failed to send notifications", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

package services

import (
	"pushservice/models"
)

type NotificationService struct {
	pushClient *PushClient
}

func NewNotificationService(pushClient *PushClient) *NotificationService {
	return &NotificationService{pushClient: pushClient}
}

func (s *NotificationService) Broadcast(subscriptions []models.Subscription, notification models.Notification) error {
	var firstErr error
	for _, subscription := range subscriptions {
		if err := s.pushClient.Send(subscription, notification); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (s *NotificationService) SendTo(subscription models.Subscription, notification models.Notification) error {
	return s.pushClient.Send(subscription, notification)
}

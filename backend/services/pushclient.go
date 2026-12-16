package services

import (
	"encoding/json"
	"fmt"
	"pushservice/models"

	"github.com/SherClockHolmes/webpush-go"
)

type PushClient struct {
	PublicKey  string
	PrivateKey string
	Subject    string
}

func (c *PushClient) Send(sub models.Subscription, notification models.Notification) error {

	payload, err := json.Marshal(notification)
	if err != nil {
		return err
	}

	response, err := webpush.SendNotification(
		payload,
		&webpush.Subscription{
			Endpoint: sub.Endpoint,
			Keys: webpush.Keys{
				P256dh: sub.Keys.P256dh,
				Auth:   sub.Keys.Auth,
			},
		},
		&webpush.Options{
			Subscriber:      c.Subject,
			VAPIDPublicKey:  c.PublicKey,
			VAPIDPrivateKey: c.PrivateKey,
			TTL:             notification.TTLSeconds,
		},
	)

	if err != nil {
		return err
	}

	defer response.Body.Close()

	if response.StatusCode < 200 ||
		response.StatusCode >= 300 {
		return fmt.Errorf(
			"push failed: %d",
			response.StatusCode,
		)
	}

	return nil
}

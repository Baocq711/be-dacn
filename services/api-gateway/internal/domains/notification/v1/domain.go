package v1

import "time"

type Notification struct {
	NotificationId string    `json:"notificationId"`
	UserId         string    `json:"userId"`
	Type           string    `json:"type"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	Data           string    `json:"data,omitempty"`
	IsRead         bool      `json:"isRead"`
	CreatedAt      time.Time `json:"createdAt"`
}

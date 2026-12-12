package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type notificationEvent struct {
	EventID         string         `json:"event_id"`
	Type            string         `json:"type"`
	Title           string         `json:"title"`
	Message         string         `json:"message"`
	RecipientUserID *uint64        `json:"recipient_user_id,omitempty"`
	Payload         map[string]any `json:"payload"`
}

func publishNotification(ctx context.Context, event notificationEvent) {
	baseURL := strings.TrimRight(envOr("PORTOPS_NOTIFICATION_URL", "http://localhost:8090"), "/")
	secret := os.Getenv("PORTOPS_NOTIFICATION_SECRET")
	if secret == "" {
		log.Printf("notification event %s skipped: PORTOPS_NOTIFICATION_SECRET is empty", event.EventID)
		return
	}
	body, err := json.Marshal(event)
	if err != nil {
		log.Printf("encode notification event %s: %v", event.EventID, err)
		return
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/events", bytes.NewReader(body))
	if err != nil {
		log.Printf("create notification request %s: %v", event.EventID, err)
		return
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Notification-Secret", secret)
	client := &http.Client{Timeout: 2 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		log.Printf("deliver notification event %s: %v", event.EventID, err)
		return
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		log.Printf("notification service rejected event %s with status %d", event.EventID, response.StatusCode)
		return
	}
	log.Printf("notification event %s delivered (status %d)", event.EventID, response.StatusCode)
}

func notificationID(kind, code, state string) string {
	if state == "" {
		return fmt.Sprintf("%s:%s", kind, code)
	}
	return fmt.Sprintf("%s:%s:%s", kind, code, state)
}

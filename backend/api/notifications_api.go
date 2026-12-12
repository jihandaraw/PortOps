package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func registerNotificationRoutes(router *gin.Engine, db *sql.DB) {
	router.GET("/api/v1/notifications", requireSession(db), listNotifications(db))
}

func listNotifications(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userValue, _ := c.Get("auth_user")
		user := userValue.(authenticatedUser)
		rows, err := db.QueryContext(c.Request.Context(), `SELECT id, event_id, event_type, title, message, payload, read_at, created_at
			FROM notifications WHERE user_id IS NULL OR user_id=? ORDER BY created_at DESC LIMIT 50`, user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil notifikasi"})
			return
		}
		defer rows.Close()
		items := make([]gin.H, 0)
		for rows.Next() {
			var id uint64
			var eventID sql.NullString
			var eventType, title, message string
			var payload []byte
			var readAt sql.NullTime
			var createdAt time.Time
			if err := rows.Scan(&id, &eventID, &eventType, &title, &message, &payload, &readAt, &createdAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca notifikasi"})
				return
			}
			var decodedPayload any
			if len(payload) > 0 {
				_ = json.Unmarshal(payload, &decodedPayload)
			}
			item := gin.H{"id": id, "event_type": eventType, "title": title, "message": message,
				"payload": decodedPayload, "created_at": createdAt, "is_read": readAt.Valid}
			if eventID.Valid {
				item["event_id"] = eventID.String
			}
			items = append(items, item)
		}
		c.JSON(http.StatusOK, items)
	}
}

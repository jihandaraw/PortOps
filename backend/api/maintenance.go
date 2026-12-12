package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type reportInput struct {
	AssetID     uint64 `json:"asset_id" binding:"required,gt=0"`
	Title       string `json:"title" binding:"required,max=180"`
	Description string `json:"description" binding:"required"`
	Severity    string `json:"severity" binding:"required,oneof=low medium high critical"`
}

type reportStatusInput struct {
	Status string `json:"status" binding:"required,oneof=verified in_progress completed rejected"`
}

type workOrderInput struct {
	ReportID    uint64  `json:"damage_report_id" binding:"required,gt=0"`
	Title       string  `json:"title" binding:"required,max=180"`
	Description string  `json:"work_description" binding:"required"`
	Priority    string  `json:"priority" binding:"required,oneof=low medium high critical"`
	AssignedTo  *uint64 `json:"assigned_to"`
}

type workOrderStatusInput struct {
	Status string `json:"status" binding:"required,oneof=in_progress completed cancelled"`
}

type maintenanceInput struct {
	ActionTaken string `json:"action_taken" binding:"required"`
	FollowUp    string `json:"follow_up"`
}

func registerMaintenanceRoutes(router *gin.Engine, db *sql.DB) {
	group := router.Group("/api/v1")
	group.POST("/reports", requireSession(db), createReport(db))
	group.GET("/reports", requireSession(db), listReports(db))
	group.PATCH("/reports/:id/status", requireSession(db), requireRoles("administrator", "maintenance_staff"), changeReportStatus(db))
	group.POST("/work-orders", requireSession(db), requireRoles("administrator", "maintenance_staff"), createWorkOrder(db))
	group.GET("/work-orders", requireSession(db), listWorkOrders(db))
	group.PATCH("/work-orders/:id/status", requireSession(db), requireRoles("administrator", "maintenance_staff"), changeWorkOrderStatus(db))
	group.POST("/work-orders/:id/records", requireSession(db), requireRoles("administrator", "maintenance_staff"), addMaintenanceRecord(db))
}

func createReport(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input reportInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "data laporan tidak valid"})
			return
		}
		user, _ := c.Get("auth_user")
		actor := user.(authenticatedUser)
		code := fmt.Sprintf("REP-%s", time.Now().UTC().Format("20060102150405.000000"))
		result, err := db.ExecContext(c.Request.Context(), `INSERT INTO damage_reports
			(report_code, asset_id, reported_by, title, description, severity) VALUES (?, ?, ?, ?, ?, ?)`,
			code, input.AssetID, actor.ID, input.Title, input.Description, input.Severity)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "laporan tidak dapat dibuat; pastikan aset tersedia"})
			return
		}
		id, _ := result.LastInsertId()
		publishNotification(c.Request.Context(), notificationEvent{
			EventID: notificationID("damage_report.created", code, ""), Type: "damage_report.created",
			Title: "Laporan kerusakan baru", Message: input.Title,
			Payload: map[string]any{"report_id": id, "report_code": code, "asset_id": input.AssetID, "reported_by": actor.ID},
		})
		c.JSON(http.StatusCreated, gin.H{"id": id, "report_code": code, "status": "reported"})
	}
}

func listReports(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(), `SELECT d.id, d.report_code, d.asset_id, a.asset_code, a.name,
			d.reported_by, u.full_name, d.title, d.description, d.severity, d.status, d.reported_at
			FROM damage_reports d JOIN assets a ON a.id=d.asset_id JOIN users u ON u.id=d.reported_by
			ORDER BY d.reported_at DESC`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil laporan"})
			return
		}
		defer rows.Close()
		items := make([]gin.H, 0)
		for rows.Next() {
			var id, assetID, userID uint64
			var code, assetCode, assetName, reporter, title, description, severity, status string
			var reportedAt time.Time
			if err := rows.Scan(&id, &code, &assetID, &assetCode, &assetName, &userID, &reporter,
				&title, &description, &severity, &status, &reportedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca laporan"})
				return
			}
			items = append(items, gin.H{"id": id, "report_code": code, "asset_id": assetID, "asset_code": assetCode,
				"asset_name": assetName, "reported_by": userID, "reporter": reporter, "title": title,
				"description": description, "severity": severity, "status": status, "reported_at": reportedAt})
		}
		c.JSON(http.StatusOK, items)
	}
}

func changeReportStatus(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := assetID(c)
		if !ok {
			return
		}
		var input reportStatusInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "status laporan tidak valid"})
			return
		}
		var old, code, title string
		if err := db.QueryRowContext(c.Request.Context(), "SELECT status, report_code, title FROM damage_reports WHERE id=?", id).Scan(&old, &code, &title); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "laporan tidak ditemukan"})
			return
		}
		if !canTransitionReport(old, input.Status) {
			c.JSON(http.StatusConflict, gin.H{"error": "transisi status laporan tidak diizinkan"})
			return
		}
		if _, err := db.ExecContext(c.Request.Context(), "UPDATE damage_reports SET status=? WHERE id=?", input.Status, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memperbarui status laporan"})
			return
		}
		publishNotification(c.Request.Context(), notificationEvent{
			EventID: notificationID("damage_report.status_changed", code, input.Status), Type: "damage_report.status_changed",
			Title: "Status laporan diperbarui", Message: fmt.Sprintf("%s: %s", code, input.Status),
			Payload: map[string]any{"report_id": id, "report_code": code, "title": title, "status": input.Status},
		})
		c.JSON(http.StatusOK, gin.H{"id": id, "status": input.Status})
	}
}

func canTransitionReport(from, to string) bool {
	switch from {
	case "reported":
		return to == "verified" || to == "rejected"
	case "verified":
		return to == "in_progress"
	case "in_progress":
		return to == "completed"
	default:
		return false
	}
}

func canTransitionWorkOrder(from, to string) bool {
	switch from {
	case "open":
		return to == "in_progress" || to == "cancelled"
	case "in_progress":
		return to == "completed" || to == "cancelled"
	default:
		return false
	}
}

func createWorkOrder(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input workOrderInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "data work order tidak valid"})
			return
		}
		user, _ := c.Get("auth_user")
		actor := user.(authenticatedUser)
		tx, err := db.BeginTx(c.Request.Context(), nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memulai transaksi"})
			return
		}
		defer tx.Rollback()
		var assetID uint64
		var reportStatus string
		if err := tx.QueryRowContext(c.Request.Context(), "SELECT asset_id, status FROM damage_reports WHERE id=? FOR UPDATE", input.ReportID).Scan(&assetID, &reportStatus); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "laporan tidak ditemukan"})
			return
		}
		if reportStatus != "verified" {
			c.JSON(http.StatusConflict, gin.H{"error": "laporan harus berstatus verified sebelum dibuatkan WO"})
			return
		}
		code := fmt.Sprintf("WO-%s", time.Now().UTC().Format("20060102150405.000000"))
		result, err := tx.ExecContext(c.Request.Context(), `INSERT INTO work_orders
			(wo_code, damage_report_id, asset_id, assigned_to, created_by, title, work_description, priority)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, code, input.ReportID, assetID, input.AssignedTo, actor.ID, input.Title, input.Description, input.Priority)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "work order tidak dapat dibuat; laporan mungkin sudah memiliki WO atau petugas tidak valid"})
			return
		}
		id, _ := result.LastInsertId()
		if _, err := tx.ExecContext(c.Request.Context(), "UPDATE damage_reports SET status='in_progress' WHERE id=?", input.ReportID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "work order dibuat tetapi gagal memperbarui laporan"})
			return
		}
		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan work order"})
			return
		}
		publishNotification(c.Request.Context(), notificationEvent{
			EventID: notificationID("work_order.created", code, ""), Type: "work_order.created",
			Title: "Work Order dibuat", Message: input.Title,
			Payload: map[string]any{"work_order_id": id, "wo_code": code, "report_id": input.ReportID, "asset_id": assetID},
		})
		c.JSON(http.StatusCreated, gin.H{"id": id, "wo_code": code, "damage_report_id": input.ReportID, "status": "open"})
	}
}

func listWorkOrders(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(), `SELECT w.id, w.wo_code, w.damage_report_id, w.asset_id, a.asset_code, a.name,
			w.assigned_to, u.full_name, w.created_by, w.title, w.work_description, w.status, w.priority, w.scheduled_at, w.created_at
			FROM work_orders w JOIN assets a ON a.id=w.asset_id LEFT JOIN users u ON u.id=w.assigned_to ORDER BY w.created_at DESC`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil work order"})
			return
		}
		defer rows.Close()
		items := make([]gin.H, 0)
		for rows.Next() {
			var id, assetID, creator uint64
			var reportID, assignee sql.NullInt64
			var assigneeName sql.NullString
			var code, assetCode, assetName, title, description, status, priority string
			var scheduled sql.NullTime
			var created time.Time
			if err := rows.Scan(&id, &code, &reportID, &assetID, &assetCode, &assetName, &assignee, &assigneeName,
				&creator, &title, &description, &status, &priority, &scheduled, &created); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca work order"})
				return
			}
			var reportIDValue, assigneeValue *uint64
			var assigneeNameValue *string
			var scheduledValue *time.Time
			if reportID.Valid {
				value := uint64(reportID.Int64)
				reportIDValue = &value
			}
			if assignee.Valid {
				value := uint64(assignee.Int64)
				assigneeValue = &value
			}
			if assigneeName.Valid {
				assigneeNameValue = &assigneeName.String
			}
			if scheduled.Valid {
				scheduledValue = &scheduled.Time
			}
			items = append(items, gin.H{"id": id, "wo_code": code, "damage_report_id": reportIDValue, "asset_id": assetID,
				"asset_code": assetCode, "asset_name": assetName, "assigned_to": assigneeValue, "assignee": assigneeNameValue,
				"created_by": creator, "title": title, "work_description": description, "status": status,
				"priority": priority, "scheduled_at": scheduledValue, "created_at": created})
		}
		c.JSON(http.StatusOK, items)
	}
}

func changeWorkOrderStatus(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := assetID(c)
		if !ok {
			return
		}
		var input workOrderStatusInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "status work order tidak valid"})
			return
		}
		tx, err := db.BeginTx(c.Request.Context(), nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memulai transaksi"})
			return
		}
		defer tx.Rollback()
		var old, code string
		var reportID sql.NullInt64
		if err := tx.QueryRowContext(c.Request.Context(), "SELECT status, damage_report_id, wo_code FROM work_orders WHERE id=? FOR UPDATE", id).Scan(&old, &reportID, &code); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "work order tidak ditemukan"})
			return
		}
		if !canTransitionWorkOrder(old, input.Status) {
			c.JSON(http.StatusConflict, gin.H{"error": "transisi status work order tidak diizinkan"})
			return
		}
		_, err = tx.ExecContext(c.Request.Context(), `UPDATE work_orders SET status=?,
			started_at=IF(?='in_progress', UTC_TIMESTAMP(), started_at), completed_at=IF(?='completed', UTC_TIMESTAMP(), completed_at) WHERE id=?`, input.Status, input.Status, input.Status, id)
		if err == nil && reportID.Valid && input.Status == "completed" {
			_, err = tx.ExecContext(c.Request.Context(), "UPDATE damage_reports SET status='completed' WHERE id=?", reportID.Int64)
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memperbarui status work order"})
			return
		}
		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan status"})
			return
		}
		publishNotification(c.Request.Context(), notificationEvent{
			EventID: notificationID("work_order.status_changed", code, input.Status), Type: "work_order.status_changed",
			Title: "Status Work Order diperbarui", Message: fmt.Sprintf("%s: %s", code, input.Status),
			Payload: map[string]any{"work_order_id": id, "wo_code": code, "status": input.Status},
		})
		c.JSON(http.StatusOK, gin.H{"id": id, "status": input.Status})
	}
}

func addMaintenanceRecord(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := assetID(c)
		if !ok {
			return
		}
		var input maintenanceInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "catatan maintenance tidak valid"})
			return
		}
		user, _ := c.Get("auth_user")
		actor := user.(authenticatedUser)
		result, err := db.ExecContext(c.Request.Context(), `INSERT INTO maintenance_records
			(work_order_id, performed_by, action_taken, follow_up, performed_at) VALUES (?, ?, ?, NULLIF(?, ''), UTC_TIMESTAMP())`,
			id, actor.ID, input.ActionTaken, input.FollowUp)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "catatan tidak dapat ditambahkan; pastikan WO ada"})
			return
		}
		recordID, _ := result.LastInsertId()
		c.JSON(http.StatusCreated, gin.H{"id": recordID, "work_order_id": id, "performed_at": time.Now().UTC()})
	}
}

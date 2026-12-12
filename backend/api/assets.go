package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var validConditions = map[string]bool{
	"good": true, "needs_attention": true, "damaged": true, "out_of_service": true,
}

type assetInput struct {
	AssetCode    string  `json:"asset_code" binding:"required,max=60"`
	Name         string  `json:"name" binding:"required,max=150"`
	CategoryID   uint64  `json:"category_id" binding:"required,gt=0"`
	LocationID   uint64  `json:"location_id" binding:"required,gt=0"`
	Manufacturer string  `json:"manufacturer" binding:"max=120"`
	Model        string  `json:"model" binding:"max=120"`
	SerialNumber string  `json:"serial_number" binding:"max=120"`
	AcquiredOn   *string `json:"acquired_on"`
	Condition    string  `json:"condition_status" binding:"required"`
	Description  string  `json:"description"`
}

type assetResponse struct {
	ID           uint64  `json:"id"`
	AssetCode    string  `json:"asset_code"`
	Name         string  `json:"name"`
	CategoryID   uint64  `json:"category_id"`
	CategoryName string  `json:"category_name"`
	LocationID   uint64  `json:"location_id"`
	LocationName string  `json:"location_name"`
	Manufacturer *string `json:"manufacturer"`
	Model        *string `json:"model"`
	SerialNumber *string `json:"serial_number"`
	AcquiredOn   *string `json:"acquired_on"`
	Condition    string  `json:"condition_status"`
	Description  *string `json:"description"`
}

func registerAssetRoutes(router *gin.Engine, db *sql.DB) {
	assets := router.Group("/api/v1/assets")
	assets.GET("/options", requireSession(db), assetOptions(db))
	assets.GET("", requireSession(db), listAssets(db))
	assets.GET("/:id", requireSession(db), getAsset(db))
	assets.POST("", requireSession(db), requireRoles("administrator", "maintenance_staff"), createAsset(db))
	assets.PUT("/:id", requireSession(db), requireRoles("administrator", "maintenance_staff"), updateAsset(db))
	assets.DELETE("/:id", requireSession(db), requireRoles("administrator"), deleteAsset(db))
}

func assetOptions(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		categories, err := db.QueryContext(c.Request.Context(), "SELECT id, name FROM asset_categories ORDER BY name")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil kategori"})
			return
		}
		defer categories.Close()
		categoryItems := make([]gin.H, 0)
		for categories.Next() {
			var id uint64
			var name string
			if err := categories.Scan(&id, &name); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca kategori"})
				return
			}
			categoryItems = append(categoryItems, gin.H{"id": id, "name": name})
		}
		locations, err := db.QueryContext(c.Request.Context(), "SELECT id, name FROM locations ORDER BY name")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil lokasi"})
			return
		}
		defer locations.Close()
		locationItems := make([]gin.H, 0)
		for locations.Next() {
			var id uint64
			var name string
			if err := locations.Scan(&id, &name); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca lokasi"})
				return
			}
			locationItems = append(locationItems, gin.H{"id": id, "name": name})
		}
		c.JSON(http.StatusOK, gin.H{"categories": categoryItems, "locations": locationItems})
	}
}

const assetSelect = `SELECT a.id, a.asset_code, a.name, a.category_id, c.name,
	a.location_id, l.name, a.manufacturer, a.model, a.serial_number,
	DATE_FORMAT(a.acquired_on, '%Y-%m-%d'), a.condition_status, a.description
	FROM assets a JOIN asset_categories c ON c.id = a.category_id
	JOIN locations l ON l.id = a.location_id`

func listAssets(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := assetSelect + " WHERE a.is_active = TRUE"
		args := []any{}
		if condition := c.Query("condition"); condition != "" {
			if !validConditions[condition] {
				c.JSON(http.StatusBadRequest, gin.H{"error": "condition tidak valid"})
				return
			}
			query += " AND a.condition_status = ?"
			args = append(args, condition)
		}
		query += " ORDER BY a.id DESC"
		rows, err := db.QueryContext(c.Request.Context(), query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil aset"})
			return
		}
		defer rows.Close()
		items := make([]assetResponse, 0)
		for rows.Next() {
			item, err := scanAsset(rows)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca data aset"})
				return
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca data aset"})
			return
		}
		c.JSON(http.StatusOK, items)
	}
}

func getAsset(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := assetID(c)
		if !ok {
			return
		}
		item, err := queryAsset(c, db, id)
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "aset tidak ditemukan"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil aset"})
			return
		}
		c.JSON(http.StatusOK, item)
	}
}

func createAsset(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input assetInput
		if err := c.ShouldBindJSON(&input); err != nil || !validConditions[input.Condition] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "payload aset tidak valid"})
			return
		}
		result, err := db.ExecContext(c.Request.Context(), `INSERT INTO assets
			(asset_code, name, category_id, location_id, manufacturer, model, serial_number, acquired_on, condition_status, description)
			VALUES (?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, ?, NULLIF(?, ''))`,
			input.AssetCode, input.Name, input.CategoryID, input.LocationID, input.Manufacturer, input.Model,
			input.SerialNumber, input.AcquiredOn, input.Condition, input.Description)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "aset tidak dapat dibuat; periksa kode unik, kategori, dan lokasi"})
			return
		}
		id, _ := result.LastInsertId()
		item, err := queryAsset(c, db, uint64(id))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "aset dibuat tetapi gagal dibaca kembali"})
			return
		}
		c.JSON(http.StatusCreated, item)
	}
}

func updateAsset(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := assetID(c)
		if !ok {
			return
		}
		var input assetInput
		if err := c.ShouldBindJSON(&input); err != nil || !validConditions[input.Condition] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "payload aset tidak valid"})
			return
		}
		result, err := db.ExecContext(c.Request.Context(), `UPDATE assets SET asset_code=?, name=?, category_id=?, location_id=?,
			manufacturer=NULLIF(?, ''), model=NULLIF(?, ''), serial_number=NULLIF(?, ''), acquired_on=?, condition_status=?, description=NULLIF(?, '')
			WHERE id=? AND is_active=TRUE`, input.AssetCode, input.Name, input.CategoryID, input.LocationID,
			input.Manufacturer, input.Model, input.SerialNumber, input.AcquiredOn, input.Condition, input.Description, id)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "aset tidak dapat diperbarui; periksa kode unik, kategori, dan lokasi"})
			return
		}
		count, _ := result.RowsAffected()
		if count == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "aset tidak ditemukan atau tidak berubah"})
			return
		}
		item, err := queryAsset(c, db, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca aset setelah diperbarui"})
			return
		}
		c.JSON(http.StatusOK, item)
	}
}

func deleteAsset(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := assetID(c)
		if !ok {
			return
		}
		result, err := db.ExecContext(c.Request.Context(), "UPDATE assets SET is_active=FALSE WHERE id=? AND is_active=TRUE", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menghapus aset"})
			return
		}
		count, _ := result.RowsAffected()
		if count == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "aset tidak ditemukan"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func assetID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id aset tidak valid"})
		return 0, false
	}
	return id, true
}

func queryAsset(c *gin.Context, db *sql.DB, id uint64) (assetResponse, error) {
	row := db.QueryRowContext(c.Request.Context(), assetSelect+" WHERE a.id=? AND a.is_active=TRUE", id)
	return scanAsset(row)
}

type rowScanner interface{ Scan(...any) error }

func scanAsset(row rowScanner) (assetResponse, error) {
	var item assetResponse
	var manufacturer, model, serial, acquired, description sql.NullString
	err := row.Scan(&item.ID, &item.AssetCode, &item.Name, &item.CategoryID, &item.CategoryName,
		&item.LocationID, &item.LocationName, &manufacturer, &model, &serial, &acquired, &item.Condition, &description)
	if err != nil {
		return item, err
	}
	item.Manufacturer = nullStringPointer(manufacturer)
	item.Model = nullStringPointer(model)
	item.SerialNumber = nullStringPointer(serial)
	item.AcquiredOn = nullStringPointer(acquired)
	item.Description = nullStringPointer(description)
	return item, nil
}

func nullStringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

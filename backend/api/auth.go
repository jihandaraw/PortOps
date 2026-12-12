package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type loginInput struct {
	Email    string `json:"email" binding:"required,email,max=191"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type authenticatedUser struct {
	ID       uint64 `json:"id"`
	Name     string `json:"full_name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}

func registerAuthRoutes(router *gin.Engine, db *sql.DB) {
	auth := router.Group("/api/v1/auth")
	auth.POST("/login", login(db))
	auth.GET("/me", requireSession(db), currentUser)
	auth.POST("/logout", requireSession(db), logout(db))
	users := router.Group("/api/v1/users", requireSession(db), requireRoles("administrator"))
	users.GET("", listUsers(db))
	users.POST("", createUser(db))
	users.DELETE("/:id", deactivateUser(db))
}

func requireRoles(allowed ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := c.Get("auth_user")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "autentikasi diperlukan"})
			return
		}
		role := user.(authenticatedUser).Role
		for _, candidate := range allowed {
			if role == candidate {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak untuk role ini"})
	}
}

type createUserInput struct {
	FullName string `json:"full_name" binding:"required,max=120"`
	Email    string `json:"email" binding:"required,email,max=191"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Role     string `json:"role" binding:"required,oneof=administrator maintenance_staff viewer"`
}

func listUsers(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(), `SELECT u.id, u.full_name, u.email, r.name, u.is_active
			FROM users u JOIN roles r ON r.id=u.role_id ORDER BY u.id`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil akun"})
			return
		}
		defer rows.Close()
		items := make([]authenticatedUser, 0)
		for rows.Next() {
			var user authenticatedUser
			if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.IsActive); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca akun"})
				return
			}
			items = append(items, user)
		}
		c.JSON(http.StatusOK, items)
	}
}

func createUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input createUserInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "data akun tidak valid"})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengamankan password"})
			return
		}
		result, err := db.ExecContext(c.Request.Context(), `INSERT INTO users (role_id, full_name, email, password_hash)
			SELECT id, ?, ?, ? FROM roles WHERE name=?`, input.FullName, input.Email, string(hash), input.Role)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "akun tidak dapat dibuat; periksa email unik dan role"})
			return
		}
		id, _ := result.LastInsertId()
		c.JSON(http.StatusCreated, gin.H{"id": id, "full_name": input.FullName, "email": input.Email, "role": input.Role, "is_active": true})
	}
}

func deactivateUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id akun tidak valid"})
			return
		}
		current, _ := c.Get("auth_user")
		if current.(authenticatedUser).ID == id {
			c.JSON(http.StatusBadRequest, gin.H{"error": "akun aktif tidak dapat menonaktifkan dirinya sendiri"})
			return
		}
		result, err := db.ExecContext(c.Request.Context(), "UPDATE users SET is_active=FALSE WHERE id=? AND is_active=TRUE", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menonaktifkan akun"})
			return
		}
		count, _ := result.RowsAffected()
		if count == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "akun tidak ditemukan"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func login(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input loginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email atau password tidak valid"})
			return
		}
		var user authenticatedUser
		var passwordHash string
		err := db.QueryRowContext(c.Request.Context(), `SELECT u.id, u.full_name, u.email, r.name, u.is_active, u.password_hash
			FROM users u JOIN roles r ON r.id=u.role_id WHERE u.email=?`, input.Email).
			Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.IsActive, &passwordHash)
		if err != nil || !user.IsActive || bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)) != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "email atau password salah"})
			return
		}

		rawToken := make([]byte, 32)
		if _, err := rand.Read(rawToken); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat sesi"})
			return
		}
		token := base64.RawURLEncoding.EncodeToString(rawToken)
		expiresAt := time.Now().UTC().Add(12 * time.Hour)
		if _, err := db.ExecContext(c.Request.Context(), `INSERT INTO user_sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)`,
			user.ID, hashToken(token), expiresAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan sesi"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"access_token": token, "token_type": "Bearer", "expires_at": expiresAt, "user": user})
	}
}

func requireSession(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.Fields(c.GetHeader("Authorization"))
		if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "bearer token diperlukan"})
			return
		}
		var user authenticatedUser
		var sessionID uint64
		err := db.QueryRowContext(c.Request.Context(), `SELECT s.id, u.id, u.full_name, u.email, r.name, u.is_active
			FROM user_sessions s JOIN users u ON u.id=s.user_id JOIN roles r ON r.id=u.role_id
			WHERE s.token_hash=? AND s.revoked_at IS NULL AND s.expires_at > UTC_TIMESTAMP()`, hashToken(header[1])).
			Scan(&sessionID, &user.ID, &user.Name, &user.Email, &user.Role, &user.IsActive)
		if err != nil || !user.IsActive {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "sesi tidak valid atau kedaluwarsa"})
			return
		}
		c.Set("auth_user", user)
		c.Set("auth_session_id", sessionID)
		c.Next()
	}
}

func currentUser(c *gin.Context) {
	user, ok := c.Get("auth_user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "sesi tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func logout(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, ok := c.Get("auth_session_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "sesi tidak ditemukan"})
			return
		}
		if _, err := db.ExecContext(c.Request.Context(), "UPDATE user_sessions SET revoked_at=UTC_TIMESTAMP() WHERE id=?", sessionID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengakhiri sesi"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

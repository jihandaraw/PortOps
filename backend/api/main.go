package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func main() {
	// Loading .env is optional; environment variables can also be provided by the host.
	if err := godotenv.Load("../../.env"); err != nil && !os.IsNotExist(err) {
		log.Fatalf("load .env: %v", err)
	}
	if len(os.Args) > 1 && os.Args[1] == "bootstrap-admin" {
		if err := bootstrapAdmin(); err != nil {
			log.Fatal(err)
		}
		return
	}

	port := envOr("PORTOPS_API_PORT", "8080")
	db, err := openDatabase()
	if err != nil {
		log.Fatalf("configure MySQL connection: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("connect to MySQL: %v", err)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), localDevelopmentCORS())
	// This app is local and does not currently sit behind a reverse proxy.
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatalf("configure trusted proxies: %v", err)
	}
	router.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"service": "portops-api", "status": "ok"})
	})
	router.GET("/health/db", func(c *gin.Context) {
		if err := db.PingContext(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"service": "portops-api", "database": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"service": "portops-api", "database": "ok"})
	})
	registerAssetRoutes(router, db)
	registerAuthRoutes(router, db)
	registerMaintenanceRoutes(router, db)
	registerNotificationRoutes(router, db)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("start API server: %v", err)
	}
}

func localDevelopmentCORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "http://localhost:5173" || origin == "http://127.0.0.1:5173" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func openDatabase() (*sql.DB, error) {
	dbConfig := mysql.Config{
		User:      envOr("PORTOPS_DB_USER", "portops_app"),
		Passwd:    os.Getenv("PORTOPS_DB_PASSWORD"),
		Net:       "tcp",
		Addr:      envOr("PORTOPS_DB_HOST", "127.0.0.1") + ":" + envOr("PORTOPS_DB_PORT", "3306"),
		DBName:    envOr("PORTOPS_DB_NAME", "portops"),
		ParseTime: true,
		Params:    map[string]string{"charset": "utf8mb4"},
	}
	return sql.Open("mysql", dbConfig.FormatDSN())
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

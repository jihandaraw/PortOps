package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCanTransitionReport(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{"reported", "verified", true},
		{"reported", "rejected", true},
		{"verified", "in_progress", true},
		{"in_progress", "completed", true},
		{"completed", "in_progress", false},
		{"rejected", "verified", false},
		{"reported", "completed", false},
	}
	for _, tc := range cases {
		if got := canTransitionReport(tc.from, tc.to); got != tc.want {
			t.Errorf("canTransitionReport(%q, %q) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestCanTransitionWorkOrder(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{"open", "in_progress", true},
		{"open", "cancelled", true},
		{"in_progress", "completed", true},
		{"in_progress", "cancelled", true},
		{"completed", "in_progress", false},
		{"cancelled", "completed", false},
		{"open", "completed", false},
	}
	for _, tc := range cases {
		if got := canTransitionWorkOrder(tc.from, tc.to); got != tc.want {
			t.Errorf("canTransitionWorkOrder(%q, %q) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestCORSPreflightForViteOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(localDevelopmentCORS())
	router.OPTIONS("/*path", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	request.Header.Set("Access-Control-Request-Method", "POST")
	request.Header.Set("Access-Control-Request-Headers", "content-type")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("allow-origin = %q", got)
	}
}

func TestCORSDoesNotAllowUnknownOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(localDevelopmentCORS())
	router.OPTIONS("/*path", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	request.Header.Set("Origin", "https://untrusted.example")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unexpected allow-origin header %q", got)
	}
}

func TestAuthProfileRequiresBearerToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	registerAuthRoutes(router, nil)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

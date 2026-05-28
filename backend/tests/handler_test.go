package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"semplapipak/backend/internal/handlers"
)

func TestResponseShapeForValidationErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/fail", func(c *gin.Context) {
		handlers.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", map[string]string{"field": "required"})
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/fail", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	if body := rec.Body.String(); body == "" || !contains(body, "VALIDATION_ERROR") || !contains(body, "\"data\":null") {
		t.Fatalf("unexpected response body: %s", body)
	}
}

func contains(value, needle string) bool {
	return len(value) >= len(needle) && (value == needle || len(needle) == 0 || stringIndex(value, needle) >= 0)
}

func stringIndex(value, needle string) int {
	for i := 0; i+len(needle) <= len(value); i++ {
		if value[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

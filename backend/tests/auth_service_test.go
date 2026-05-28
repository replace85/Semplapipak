package tests

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"semplapipak/backend/internal/config"
	"semplapipak/backend/internal/database"
	"semplapipak/backend/internal/repositories"
	"semplapipak/backend/internal/services"
)

func testAuthService(t *testing.T) *services.AuthService {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	return services.NewAuthService(repositories.New(db), config.Config{
		JWTSecret: "test-secret-that-is-long-enough-for-hmac",
		JWTTTL:    time.Hour,
	})
}

func TestRegisterHashesPasswordAndLoginIssuesToken(t *testing.T) {
	auth := testAuthService(t)
	user, err := auth.Register("Owner@Example.com", "Owner", "secure-password-123")
	if err != nil {
		t.Fatal(err)
	}
	if user.PasswordHash == "secure-password-123" {
		t.Fatal("password was stored in plaintext")
	}

	_, token, err := auth.Login("owner@example.com", "secure-password-123")
	if err != nil {
		t.Fatal(err)
	}
	if token == "" {
		t.Fatal("expected token")
	}
}

func TestLoginRejectsBadPassword(t *testing.T) {
	auth := testAuthService(t)
	if _, err := auth.Register("owner@example.com", "Owner", "secure-password-123"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Login("owner@example.com", "wrong-password"); err == nil {
		t.Fatal("expected invalid credentials")
	}
}

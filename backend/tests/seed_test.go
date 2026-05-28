package tests

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"semplapipak/backend/internal/config"
	"semplapipak/backend/internal/database"
	"semplapipak/backend/internal/models"
)

func TestSeedDefaultUserCreatesAdminOnce(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		SeedDefaultUser:  true,
		SeedUserEmail:    "Owner@Example.com",
		SeedUserName:     "Owner",
		SeedUserPassword: "secure-password-123",
	}

	if err := database.SeedDefaultUser(db, cfg); err != nil {
		t.Fatal(err)
	}
	if err := database.SeedDefaultUser(db, cfg); err != nil {
		t.Fatal(err)
	}

	var count int64
	if err := db.Model(&models.User{}).Where("email = ?", "owner@example.com").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one seeded user, got %d", count)
	}

	var user models.User
	if err := db.Where("email = ?", "owner@example.com").First(&user).Error; err != nil {
		t.Fatal(err)
	}
	if user.Role != models.RoleAdmin {
		t.Fatalf("expected admin role, got %s", user.Role)
	}
	if user.PasswordHash == "secure-password-123" {
		t.Fatal("seed password was stored in plaintext")
	}
}

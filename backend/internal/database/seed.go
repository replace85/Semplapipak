package database

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"semplapipak/backend/internal/config"
	"semplapipak/backend/internal/models"
)

func SeedDefaultUser(db *gorm.DB, cfg config.Config) error {
	if !cfg.SeedDefaultUser {
		return nil
	}

	email := strings.ToLower(strings.TrimSpace(cfg.SeedUserEmail))
	var existing models.User
	err := db.Where("email = ?", email).First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.SeedUserPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return db.Create(&models.User{
		Email:        email,
		Name:         strings.TrimSpace(cfg.SeedUserName),
		PasswordHash: string(hash),
		Role:         models.RoleAdmin,
	}).Error
}

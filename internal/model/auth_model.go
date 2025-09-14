package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Auth struct {
	ID         uuid.UUID      `gorm:"primary_key"`
	UserID     uuid.UUID      `gorm:"not null"`
	Password   string         `gorm:"not null"`
	Provider   string         `gorm:"not null"`
	ProviderID string         `gorm:"not null"`
	CreatedAt  time.Time      `gorm:"autoCreateTime"`
	UpdatedAt  time.Time      `gorm:"autoUpdateTime"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}

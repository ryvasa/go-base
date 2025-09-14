package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID `gorm:"primaryKey;type:varchar(36)"`
	FirstName string    `gorm:"size:100;not null;type:varchar(100)"`
	LastName  string    `gorm:"size:100;not null;type:varchar(100)"`
	Email     string    `gorm:"unique;not null;type:varchar(255)"`
	RoleID    int64     `gorm:"not null;default:3"`
	// Role      Role           `gorm:"foreignKey:RoleID"`
	Phone     string         `gorm:"type:varchar(20)"`
	Verified  bool           `gorm:"not null;default:false"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

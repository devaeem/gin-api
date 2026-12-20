package model

import (
	"time"

	"github.com/devaeem/api/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID   `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email     string      `gorm:"uniqueIndex;not null"`
	Password  string      `gorm:"not null"`
	FullName  string      `gorm:"not null"`
	Role      domain.Role `gorm:"type:varchar(20);default:'user';not null"`
	Phone     string
	Provider  domain.Provider `gorm:"type:varchar(20);default:'credential';not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

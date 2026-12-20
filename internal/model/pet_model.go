package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Pet struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`

	Name string `gorm:"not null"`

	CategoryID     *uuid.UUID   `gorm:"type:uuid;index"`
	Category       *PetCategory `gorm:"foreignKey:CategoryID"`
	Breed          string
	BirthDate      *time.Time `gorm:"type:date"`
	ChronicDisease string
	Medication     string
	Description    string
	WeightKg       *float64 `gorm:"type:numeric(6,2)"`
	HeightCm       *float64 `gorm:"type:numeric(6,2)"`
	ImageDoc       string
	Vaccines       []Vaccine `gorm:"foreignKey:PetID;constraint:OnDelete:CASCADE;"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index"`
	User   User      `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

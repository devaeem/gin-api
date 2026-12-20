package model

import (
	"time"

	"github.com/google/uuid"
)

type Vaccine struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	PetID        uuid.UUID `gorm:"type:uuid;not null;index"`
	Name         string    `gorm:"not null"`
	VaccinatedAt time.Time `gorm:"type:date;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

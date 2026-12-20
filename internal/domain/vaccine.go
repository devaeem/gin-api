package domain

import (
	"time"

	"github.com/google/uuid"
)

type Vaccine struct {
	ID           uuid.UUID
	PetID        uuid.UUID
	Name         string
	VaccinatedAt time.Time
}

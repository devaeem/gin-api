package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type Provider string

const (
	ProviderGoogle     Provider = "google"
	ProviderCredential Provider = "credential"
)

type User struct {
	ID        uuid.UUID
	Email     string
	Password  string
	FullName  string
	Role      Role
	Phone     string
	Provider  Provider
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (u User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	List(ctx context.Context, limit, offset int) ([]User, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	Update(ctx context.Context, id uuid.UUID, fullName, phone string) error
	UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error
	Delete(ctx context.Context, id uuid.UUID) error
	Restore(ctx context.Context, id uuid.UUID) error
}

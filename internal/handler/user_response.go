package handler

import (
	"time"

	"github.com/devaeem/api/internal/domain"
	"github.com/google/uuid"
)

type userResponse struct {
	ID        uuid.UUID       `json:"id"`
	Email     string          `json:"email"`
	FullName  string          `json:"full_name"`
	Role      domain.Role     `json:"role"`
	Phone     string          `json:"phone"`
	Provider  domain.Provider `json:"provider"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func newUserResponse(user domain.User) userResponse {
	return userResponse{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		Role:      user.Role,
		Phone:     user.Phone,
		Provider:  user.Provider,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func newUserListResponse(users []domain.User) []userResponse {
	items := []userResponse{}
	for _, user := range users {
		items = append(items, newUserResponse(user))
	}
	return items
}

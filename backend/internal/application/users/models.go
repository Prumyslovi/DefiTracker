package users

import "time"

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	AvatarPath *string  `json:"avatar_path,omitempty"`
	Availability string `json:"availability"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateInput struct {
	Email string
	Password string
	FirstName string
	LastName string
}

type ProfileInput struct {
	Availability *string
	Avatar *string
	Email string
	FirstName string
	LastName string
}


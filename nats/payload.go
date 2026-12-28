package nats

import (
	"time"
)

// payloads for service events
type UserCreatedPayload struct {
	UserID       string    `json:"user_id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Age          int       `json:"age"`
	Phone        string    `json:"phone"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	ProfileImage string    `json:"profile_image,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type TrainerRegisteredPayload struct {
	UserID          string   `json:"user_id"`
	Name            string   `json:"name"`
	Age             int      `json:"age"`
	Phone           string   `json:"phone"`
	ProfileImage    string   `json:"profile_image,omitempty"`
	Bio             string   `json:"bio"`
	Specializations []string `json:"specializations"`
	ExperienceYears int      `json:"experience_years"`
	Certifications  []string `json:"certifications"`
	HourlyRate      float64  `json:"hourly_rate"`
}

type UserDeletedPayload struct {
	UserID string `json:"user_id"`
}

type TrainerStatusPayload struct {
	UserID string `json:"user_id"`
	Status string `json:"status"`
}

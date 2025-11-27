package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	FirstName   *string            `json:"first_name" validate:"required"`
	LastName    *string            `json:"last_name" validate:"required"`
	Email       *string            `json:"email" validate:"required,email"`
	Phone       *string            `json:"phone" validate:"required"`
	Password    *string            `json:"password" validate:"required,min=6"`
	Token       *string            `json:"token"`
	RefreshToken *string           `json:"refresh_token"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

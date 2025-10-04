package models

import "time"

type Admin struct {
	ID         string    `json:"id"`
	CompanyID  string    `json:"company_id" validate:"required"`
	Name       *string   `json:"name" validate:"required"`
	Email      *string   `json:"email" validate:"required,email"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}

package models

import (
	"time"
)

type Employee struct {
	ID          int       `json:"id"`
	Name        *string   `json:"name" validate:"required"`
	Email       *string   `json:"email" validate:"required"`
	Company_id  *string   `json:"company_id" validate:"required"`
	User_id     string    `json:"user_id" validate:"required"`
	Designation *string   `json:"designation"`
	Role        *string   `json:"role" validate:"required"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
}

type EmployeeREST struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	User_id     string    `json:"user_id"`
	Designation string    `json:"designation"`
	Role        string    `json:"role"`
	Company     Company   `json:"company"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
}

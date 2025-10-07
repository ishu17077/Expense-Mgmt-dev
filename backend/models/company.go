package models

import "time"

type Company struct {
	ID            int       `json:"id"`
	Name          *string   `json:"name" validate:"required"`
	Address       *string   `json:"address"`
	Is_active     bool		`json:"is_active"`
	Currency_code *string   `json:"currency" validate:"required"`
	Created_at    time.Time `json:"created_at"`
	Updated_at    time.Time `json:"updated_at"`
}

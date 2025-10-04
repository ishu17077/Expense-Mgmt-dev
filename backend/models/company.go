package models

import "time"

type Company struct {
	ID            string    `json:"id"`
	Name          *string   `json:"name" validate:"required"`
	Address       *string   `json:"address"`
	Currency_code *string   `json:"currency" validate:"required"`
	Created_at    time.Time `json:"created_at"`
	Updated_at    time.Time `json:"updated_at"`
}


package models

import "time"

type Request struct {
	ID          int       `json:"id"`
	To          *string   `json:"to" validate:"required"`
	Is_approved bool      `json:"is_approved"`
	Receipt_id  int       `json:"receipt_id" validate:"required"`
	Company_id  int       `json:"company_id"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
}

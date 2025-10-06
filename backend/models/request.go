package models

import "time"

type Request struct {
	ID           int       `json:"id"`
	To           *string   `json:"to" validate:"required"`
	Status       string    `json:"status"`
	Step_id      int       `json:"step_id"`
	Is_mandatory bool      `json:"is_mandatory"`
	Receipt_id   int       `json:"receipt_id" validate:"required"`
	Company_id   int       `json:"company_id"`
	Created_at   time.Time `json:"created_at"`
	Updated_at   time.Time `json:"updated_at"`
}

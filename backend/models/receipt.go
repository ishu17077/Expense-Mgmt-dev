package models

import "time"

type Receipt struct {
	ID              int        `json:"id"`
	Company_id      int        `json:"company_id"`
	From            int        `json:"from"`
	Time            *time.Time `json:"time" validate:"required"` //TODO: We may have to parse this date
	Category        *string    `json:"category" validate:"required"`
	Paid_by         int        `json:"paid_by" validate:"required"`
	Remarks         *string    `json:"remarks"`
	Amount          *float32   `json:"amount" validate:"required"`
	Current_step_id int        `json:"current_step_id"`
	Status          string     `json:"status"`
	Currency_code   *string    `json:"currency_code" validate:"required,len=3"`
	Reason          *string    `json:"reason"`
	Is_approved     bool       `json:"is_approved"`
	Created_at      time.Time  `json:"created_at"`
	Updated_at      time.Time  `json:"updated_at"`
}

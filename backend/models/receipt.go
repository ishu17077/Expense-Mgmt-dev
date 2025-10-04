package models

import "time"

type Receipt struct {
	ID            int        `json:"id"`
	Company_id    int        `json:"company_id" validate:"required"`
	From          int        `json:"from" validate:"required"`
	Time          *time.Time `json:"time" validate:"required"` //TODO: We may have to parse this date
	Category      *string    `json:"category" validate:"required"`
	Paid_by       *string    `json:"paid_by" validate:"required"`
	Remarks       *string    `json:"remarks"`
	Amount        *float32   `json:"amount" validate:"required"`
	Status        string     `json:"status"`
	Currency_code *string    `json:"currency_code" validate:"required,len=3"`
	Approved      bool       `json:"approved"`
	Created_at    time.Time  `json:"created_at"`
	Updated_at    time.Time  `json:"updated_at"`
}

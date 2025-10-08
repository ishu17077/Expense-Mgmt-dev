package models

import "time"

type Request struct {
	ID         int       `json:"id"`
	To         *string   `json:"to"`
	Status     string    `json:"status" validate:"required,eq=APPROVED|eq=REJECTED"`
	Step_id    int       `json:"step_id"`
	Receipt_id int       `json:"receipt_id"`
	Company_id int       `json:"company_id"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}

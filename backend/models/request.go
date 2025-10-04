package models

type Request struct {
	ID          int     `json:"id"`
	To          *string `json:"to" validate:"required"`
	Is_approved bool    `json:"is_approved"`
	Receipt_id  int     `json:"receipt_id" validate:"required"`
	Company_id  int     `json:"company_id"`
}

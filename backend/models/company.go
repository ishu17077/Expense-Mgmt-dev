package models

type Company struct {
	ID            string  `json:"id"`
	Name          *string `json:"name"`
	Address       *string `json:"address"`
	Currency_code *string `json:"currency"`
}

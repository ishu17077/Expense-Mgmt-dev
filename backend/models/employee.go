package models

type Employee struct {
	ID                int     `json:"id"`
	Name              *string `json:"name" validate:"required"`
	Email             *string `json:"email" validate:"required"`
	Password          *string `json:"password" validate:"required"`
	Designation       *string `json:"designation" validate:"required"`
	Approval_required bool    `json:"approval_required"`
	Access_level      *string `json:"access_level" validate:"required"`
}

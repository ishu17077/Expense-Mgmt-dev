package models

type ApprovalChain struct {
	ID             int     `json:"id"`
	Is_mandatory   bool    `json:"is_mandatory" validate:"required"`
	Hierarchy      float32 `json:"hierarchy"`
	Employee_id    int     `json:"employee_id" validate:"required"`
	Company_id     int     `json:"company_id" validate:"required"`
	Access_level   string  `json:"access_level" validate:"required"`
}

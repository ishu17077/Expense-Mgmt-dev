package models

type ApprovalChain struct {
	ID             int     `json:"id"`
	Is_required    bool    `json:"is_required" validate:"required"`
	Hierarchy      int     `json:"hierarchy" validate:"required"`
	Employee_id    int     `json:"employee_id" validate:"required"`
	Min_percentage float32 `json:"min_percentage" validate:"required"`
}

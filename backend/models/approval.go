package models

import "time"

type ApprovalChain struct {
	ID            int       `json:"id"`
	Chain_context *string   `json:"chain_context"`
	Is_active     bool      `json:"is_active"`
	Amount_min    float32   `json:"amount_min"`
	Amount_max    float32   `json:"amount_max"`
	Company_id    int       `json:"company_id" validate:"required"`
	Created_at    time.Time `json:"created_at"`
	Updated_at    time.Time `json:"updated_at"`
}

type ApprovalSteps struct {
	ID            int       `json:"id"`
	Chain_id      *int      `json:"chain_id"`
	Is_first_step bool      `json:"is_first_step"`
	Next_step_id  int       `json:"next_step_id"`
	Description   string    `json:"description"`
	Created_at    time.Time `json:"created_at"`
	Updated_at    time.Time `json:"updated_at"`
}

// ? Default to percentage of people and we can check the below colunms for what type of rule it is
type ApprovalRules struct {
	ID                  int       `json:"id"`
	Step_id             int       `json:"step_id"`
	Rule_type           *string   `json:"rule_type"`
	Required_percentage *float32  `json:"required_percentage" validate:"required_without_all=Required_count,Role_override"`
	Required_count      *float32  `json:"required_count" validate:"required_without_all=Required_percentage,Role_override"`
	Required_role       *string   `json:"required_role" validate:"required_without_all=Required_percentage,Required_count"`
	Logical_operator    string    `json:"logical_operator"`
	Created_at          time.Time `json:"created_at"`
	Updated_at          time.Time `json:"updated_at"`
}

type StepApprover struct {
	Step_id       int     `json:"step_id" validate:"required"`
	Required_role *string `json:"required_role" validate:"required"` //? from roles
}

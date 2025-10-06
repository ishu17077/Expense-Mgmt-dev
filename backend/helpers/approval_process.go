package helpers

import (
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/ishu17077/Expense-Mgmt-Odoo/database"
	"github.com/ishu17077/Expense-Mgmt-Odoo/models"
	"golang.org/x/net/context"
)

func InitialRequest(ctx *context.Context, receipt models.Receipt) error {
	//TODO: Redo Impl
	rows, err := database.DB.QueryContext(*ctx,
		`WITH selected_chain AS (
			  SELECT id FROM approval_chains
			  WHERE company_id = $1
			    AND $2 >= amount_min
			    AND ($2 <= amount_max OR amount_max IS NULL)
			  LIMIT 1
			)
			SELECT DISTINCT ON (emp.id) -- This is the main change
			    ac.id as chain_id,
			    ac.chain_context as chain_context,
			    asteps.id as step_id,
			    asteps.description,
			    ar.rule_type,
			    ar.required_percentage,
			    ar.required_count,
			    ar.required_role,
			    ar.logical_operator,
			    sa.required_role AS role_to_send,
			    sa.is_mandatory,
			    emp.name AS emp_name,
			    emp.id AS emp_id
			FROM
			    approval_chains AS ac
			    INNER JOIN approval_steps AS asteps ON ac.id = asteps.chain_id
			    INNER JOIN approval_rules AS ar ON asteps.id = ar.step_id
			    INNER JOIN step_approvers sa ON asteps.id = sa.step_id
			    INNER JOIN employees emp ON ac.company_id = emp.company_id
			                          AND ((sa.required_employee IS NULL AND emp.role = sa.required_role) OR sa.required_employee = emp.id)
			WHERE
			    ac.id = (SELECT id FROM selected_chain) AND ac.is_active = TRUE AND asteps.is_first_step = TRUE
			ORDER BY
			    emp.id, sa.is_mandatory DESC;`, receipt.Company_id, *receipt.Amount)
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() == false {
		return errors.New("No Approval Pipeline created")
	}
	nowTime, _ := time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

	var requests []models.Request
	for rows.Next() {
		//* Future use if ncecessary
		var chainId string
		var chainContext *string
		var stepId int
		var description *string
		var ruleType string
		var requiredPercentage *float32
		var requiredCount *int
		var requiredRole *string
		var logicalOperator string
		var rolesToSend *string
		var isMandatody bool
		var empId string
		var request models.Request

		if err := rows.Scan(&chainId, &chainContext, &stepId, &description, &ruleType, &requiredPercentage, &requiredCount, &requiredRole, &logicalOperator, &rolesToSend, &isMandatody, &empId); err != nil {
			log.Print(err.Error())
			continue
		}
		request.Receipt_id = receipt.ID
		request.Company_id = receipt.Company_id
		request.To = &empId
		request.Status = "PENDING"
		request.Is_mandatory = isMandatody
		request.Step_id = stepId
		request.Created_at = nowTime
		request.Updated_at = nowTime
		requests = append(requests, request)
	}
	txn, err := database.DB.BeginTx(*ctx, &sql.TxOptions{})

	if err != nil {
		log.Println("Error executing transaction for requests")
		defer txn.Rollback()
		return err
	}

	for _, request := range requests {
		_, err := txn.ExecContext(*ctx, "INSERT INTO requests(\"to\", status, receipt_id, company_id) VALUES($1, $2, $3, $4)", *request.To, request.Status, request.Receipt_id, request.Company_id)
		if err != nil {
			log.Print(err.Error())
			continue
		}
	}

	if requests == nil {
		return errors.New("No Approval Piepline Created")
	}
	return nil
}

// TODO: Impl
func ReceiptNextStep(ctx *context.Context, receipt models.Receipt) error {
	var requests []models.Request
	rows, err := database.DB.Exec("SELECT * FROM requests WHERE company_id = $1 AND step_id = $2", receipt.Company_id, receipt.Current_step_id)

	if err != nil {
		return err
	}

	
	return nil
}

//TODO E-mail Impl

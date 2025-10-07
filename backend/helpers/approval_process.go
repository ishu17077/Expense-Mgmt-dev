package helpers

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/ishu17077/Expense-Mgmt-Odoo/database"
	"github.com/ishu17077/Expense-Mgmt-Odoo/models"
	"golang.org/x/net/context"
)

func InitialReceiptRequests(ctx *context.Context, receipt models.Receipt) error {
	//TODO: Redo Impl

	res, err := database.DB.ExecContext(*ctx,
		`WITH selected_chain AS (
		    SELECT id
		    FROM approval_chains
		    WHERE company_id = $1
		      AND $2 >= amount_min
		      AND ($2 <= amount_max OR amount_max IS NULL)
		    LIMIT 1
		),
		first_step AS (
		    SELECT asteps.id
		    FROM approval_chains AS ac
		    JOIN approval_steps AS asteps ON ac.id = asteps.chain_id
		    WHERE ac.id = (SELECT id FROM selected_chain)
		      AND ac.is_active = TRUE
		      AND asteps.is_first_step = TRUE
		    LIMIT 1
		),
		updated_receipt AS (
		    UPDATE receipts
		    SET step_id = (SELECT id FROM first_step)
		    WHERE id = $3
		)
		INSERT INTO requests("to", status, receipt_id, company_id, step_id, created_at, updated_at)
		SELECT DISTINCT ON (emp.id)
		    emp.id,
		    'PENDING',
		    $3,
		    $1,
		    (SELECT id FROM first_step),
		    NOW(),
		    NOW()
		FROM
		    approval_chains AS ac
		    INNER JOIN approval_steps AS asteps ON ac.id = asteps.chain_id
		    INNER JOIN approval_rules AS ar ON asteps.id = ar.step_id
		    INNER JOIN step_approvers sa ON asteps.id = sa.step_id
		    INNER JOIN employees emp ON ac.company_id = emp.company_id
		                          AND ((sa.required_employee IS NULL AND emp.role = sa.required_role) OR sa.required_employee = emp.id)
		WHERE
		    asteps.id = (SELECT id FROM first_step)
		ORDER BY
		    emp.id, sa.is_mandatory`, receipt.Company_id, *receipt.Amount, receipt.ID)

	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if rowsAffected == 0 || err != nil {
		return errors.New("No Approval Piepline Found")
	}
	return nil
}

func OnRequestStateChange(receipt models.Receipt) error {
	var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
	apMixed := database.DB.QueryRowContext(ctx, `SELECT  ac.*, ast.*, ar.* 
	FROM approval_rules 
	INNER JOIN approval_steps ast Current_step_id
		ON ast.id = approval_rules.step_id 
	INNER JOIN approval_chains ac 
		ON ac.id = ast.chain_id 
	INNER JOIN approval_rules ar
		ON ast.id = ar.step_id 
	WHERE ast.id = $1 AND ac.is_active = TRUE`, receipt.Current_step_id)
	defer cancel()
	if apMixed.Err() != nil {
		return apMixed.Err()
	}
	var apChain models.ApprovalChain
	var apStep models.ApprovalSteps
	var apRules models.ApprovalRules
	if err := apMixed.Scan(&apChain.ID, &apChain.Company_id, &apChain.Chain_context, &apChain.Is_active,
		&apChain.Updated_at, &apChain.Created_at, &apChain.Amount_min, &apChain.Amount_max,
		&apStep.ID, &apStep.Chain_id, &apStep.Is_first_step, &apStep.Next_step_id,
		&apStep.Description, &apStep.Updated_at, &apStep.Created_at,
		&apRules.ID, &apRules.Step_id, &apRules.Rule_type, &apRules.Required_percentage, &apRules.Required_count,
		&apRules.Logical_operator, &apRules.Created_at, &apRules.Updated_at); err != nil {
		return err
	}
	empSaReqRows, err := database.DB.QueryContext(ctx, `SELECT DISTINCT ON (emp.id)  
		sa.is_mandatory, 
		sa.can_override,
		r.status,
		emp.name,
		emp.role,
		FROM step_approvers sa
    		INNER JOIN employees emp ON sa.company_id = emp.company_id AND (emp.role = sa.required_role OR emp.id = sa.required_employee)
    		INNER JOIN requests r ON r."to" = emp.id
		WHERE sa.company_id = $1 AND sa.step_id = $2 AND receipt_id = $3`,
		receipt.Company_id, receipt.Current_step_id, receipt.ID)

	if err != nil {
		return err
	}

	var pR uint16 = 0 //? Pending Requests
	var aR uint16 = 0 //? Approved Requests
	var rR uint16 = 0 //? Rejected Requests
	defer empSaReqRows.Close()
	for empSaReqRows.Next() {
		var isReqMandatory bool
		var canOverride bool
		var statusString string
		var empName string
		var empRole string
		if err := empSaReqRows.Scan(&isReqMandatory, &canOverride, &statusString, &empName, &empRole); err != nil {
			log.Print(err.Error())
			continue
		}
		var status Status = StatusParser(statusString)

		if isReqMandatory && status == REJECTED {
			return onReceiptRejected(&ctx, receipt, &empName, &empRole)
		}

		if isReqMandatory && status == PENDING {
			*receipt.Reason = "Approval awaited  for " + empName + ": " + empRole
			database.DB.Exec("UPDATE receipts SET reason = $1 WHERE id = $2", *receipt.Reason, receipt.ID)
			return nil
		}

		if canOverride {
			if apRules.Logical_operator == "OR" && status == APPROVED {
				return onStepAccepted(&ctx, receipt, apStep.Next_step_id)
			} else if apRules.Logical_operator == "AND" && status == REJECTED {
				return onReceiptRejected(&ctx, receipt, &empName, &empRole)
			} else if apRules.Logical_operator == "AND" && status == PENDING {
				//! It could be awaited from team too
				*receipt.Reason = "Approval awaited for " + empName + ": " + empRole
				database.DB.Exec("UPDATE receipts SET reason = $1 WHERE id = $2", *receipt.Reason, receipt.ID)
				return nil
			}
		}
		//TODO: IMPL
		switch status {
		case PENDING:
			pR++
		case REJECTED:
			rR++
		case APPROVED:
			aR++
		}

	}
	var acceptance float32 = float32(aR / (aR + pR + rR) * 100.0)
	var rejectance float32 = float32(rR / (aR + pR + rR) * 100.0)

	if (apRules.Required_percentage != nil && *apRules.Required_percentage >= acceptance) || (apRules.Required_count != nil && *apRules.Required_count <= aR) {
		return onStepAccepted(&ctx, receipt, apStep.Next_step_id)
	}

	if (apRules.Required_percentage != nil && 1-*apRules.Required_percentage <= rejectance) || (apRules.Required_count != nil && rR >= aR+pR+rR-*apRules.Required_count) {
		return onReceiptRejected(&ctx, receipt, nil, nil)
	}

	*receipt.Reason = fmt.Sprintf("Approval rate: %.2f", acceptance)
	database.DB.Exec("UPDATE receipts SET reason = $1 WHERE id = $2", *receipt.Reason, receipt.ID)
	return nil
}

func onReceiptRejected(ctx *context.Context, receipt models.Receipt, rejectedByName *string, rejectedByRole *string) error {

	txn, err := database.DB.BeginTx(*ctx, nil)
	if err != nil {
		return err
	}
	defer txn.Rollback()
	_, err = txn.ExecContext(*ctx, "UPDATE requests SET status = 'NOT_REQUIRED', updated_at = NOW() WHERE step_id = $1 AND status = 'PENDING'", receipt.Current_step_id)
	if err != nil {
		return err
	}
	var reason string = "Rejected in chain"
	if rejectedByName != nil || rejectedByRole != nil {
		reason = "Rejected by " + *rejectedByName + ": " + *rejectedByRole
	}
	_, err = txn.ExecContext(*ctx, "UPDATE receipts SET status = 'REJECTED', reason = $1, updated_at = NOW() WHERE ID = $2", reason, receipt.ID)
	if err != nil {
		return err
	}

	if err := txn.Commit(); err != nil {
		return err
	}
	return nil
}

func onStepAccepted(ctx *context.Context, receipt models.Receipt, nextStepId *int) error {
	_, err := database.DB.ExecContext(*ctx, "UPDATE requests SET status = 'NOT_REQUIRED', updated_at = NOW() WHERE step_id = $1 AND status = 'PENDING'", receipt.Current_step_id)
	if err != nil {
		return err
	}
	if nextStepId == nil {
		return onReceiptAccept(ctx, receipt)
	}

	return receiptNextStep(ctx, receipt, *nextStepId)
}

func receiptNextStep(ctx *context.Context, receipt models.Receipt, nextStepId int) error {
	_, err := database.DB.ExecContext(*ctx, `updated_receipt AS (
		    UPDATE receipts
		    SET step_id = $3
		    WHERE id = $2
		)
		INSERT INTO requests("to", status, receipt_id, company_id, step_id, created_at, updated_at)
		SELECT DISTINCT ON (emp.id)
		    emp.id,
		    'PENDING',
		    $2,
		    $1,
		    $3,
		    NOW(),
		    NOW()
		FROM
		    approval_steps AS asteps
		    INNER JOIN approval_rules AS ar ON ar.step_id = $3
		    INNER JOIN step_approvers sa ON asteps.id = sa.step_id
		    INNER JOIN employees emp ON asteps.company_id = emp.company_id
		                          AND ((sa.required_employee IS NULL AND emp.role = sa.required_role) OR sa.required_employee = emp.id)
		WHERE
		    asteps.id = $3
		ORDER BY
		    emp.id, sa.is_mandatory`, receipt.Company_id, receipt.ID, nextStepId)

	return err
}

func onReceiptAccept(ctx *context.Context, receipt models.Receipt) error {
	txn, err := database.DB.BeginTx(*ctx, nil)
	if err != nil {
		return err
	}
	defer txn.Rollback()
	_, err = txn.ExecContext(*ctx, "UPDATE requests SET status = 'NOT_REQUIRED', updated_at = NOW() WHERE step_id = $1 AND status = 'PENDING'", receipt.Current_step_id)
	if err != nil {
		return err
	}
	_, err = txn.ExecContext(*ctx, "UPDATE receipts SET status = 'APPROVED', updated_at = NOW() WHERE ID = $1", receipt.ID)
	if err != nil {
		return err
	}

	if err := txn.Commit(); err != nil {
		return err
	}
	return nil
}

//TODO E-mail Impl

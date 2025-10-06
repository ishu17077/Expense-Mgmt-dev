package helpers

import (
	"errors"
	"log"

	"github.com/ishu17077/Expense-Mgmt-Odoo/database"
	"github.com/ishu17077/Expense-Mgmt-Odoo/models"
	"golang.org/x/net/context"
)

func InitialRequest(ctx context.Context, receipt models.Receipt) error {
	//TODO: Redo Impl
	rows, err := database.DB.QueryContext(ctx,
		`WITH selected_chain AS (SELECT * FROM approval_chains
			WHERE company_id = $1
			AND $2 >= amount_min
			AND ($2 <= amount_max OR amount_max IS NULL) LIMIT 1)
            SELECT
                ac.*,
                asteps.*
            FROM approval_chains AS ac
                INNER JOIN approval_steps AS asteps
                    ON ac.id = asteps.chain_id
                INNER JOIN approval_rules AS ar
                    ON asteps.id = ar.step_id
            WHERE ac.id = (SELECT id FROM selected_chain)
            ORDER BY asteps.is_first_step DESC
            LIMIT 1;`, receipt.Company_id, *receipt.Amount)
	if err != nil {
		return err
	}

	var requests []models.Request

	for rows.Next() {
		var request models.Request
		request.Receipt_id = receipt.ID
		request.Company_id = receipt.Company_id
		if err := rows.Scan(nil, nil, nil, &request.To, nil, nil); err != nil {
			log.Print(err.Error())
			continue
		}
		request.Is_approved = false
		requests = append(requests, request)
	}
	for _, request := range requests {
		_, err := database.DB.Exec("INSERT INTO requests(\"to\", is_approved, receipt_id) VALUES($1, $2, $3)", *request.To, request.Is_approved, request.Receipt_id)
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
func OnApproval() {

}

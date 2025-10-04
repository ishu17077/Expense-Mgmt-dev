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
		`SELECT approval_chain.* 
	FROM  (SELECT * 
	FROM approval_chain 
	WHERE company_id = $1 
	ORDER BY hierarchy LIMIT 1) AS first_approval_chain 
	INNER JOIN approval_chain 
	ON approval_chain.company_id = first_approval_chain.company_id
	AND approval_chain.hierarchy = first_approval_chain.hierarchy
	`, receipt.Company_id)
	if err != nil {
		return err
	}
	defer rows.Close()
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

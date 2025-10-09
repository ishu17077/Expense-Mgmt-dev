package helpers

import (
	"context"
	"time"

	"github.com/ishu17077/Expense-Mgmt-Odoo/database"
	"github.com/ishu17077/Expense-Mgmt-Odoo/models"
)

func VerifyToken(token *string) *models.Employee {
	if token == nil || *token == "" {
		return nil
	}
	var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res := database.DB.QueryRowContext(ctx, "SELECT * FROM employees AS emp INNER JOIN users ON emp.user_id = users.id INNER JOIN session ses ON ses.user_id = users.id WHERE ses.token = $1", *token)
	
}

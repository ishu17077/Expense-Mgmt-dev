package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ishu17077/Expense-Mgmt-Odoo/database"
	"github.com/ishu17077/Expense-Mgmt-Odoo/models"
)

func GetReceipts() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		//Assume admin who can view all receipts;
		rows, err := database.DB.QueryContext(ctx, "SELECT * FROM receipts WHERE company_id = $1", companyId)
		defer cancel()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error listing receipts"})
			return
		}
		var receipts []models.Receipt
		for rows.Next() {
			var receipt models.Receipt
			if err := rows.Scan(&receipt.ID, &receipt.Company_id, &receipt.From, &receipt.Time,
				&receipt.Category, &receipt.Paid_by, &receipt.Remarks, &receipt.Amount, &receipt.Status,
				&receipt.Currency_code, &receipt.Created_at, &receipt.Updated_at, &receipt.Approved); err != nil {
				log.Print(err.Error())
				continue
			}
			receipts = append(receipts, receipt)
		}
		if receipts == nil {
			c.JSON(http.StatusOK, []any{})
			return
		}
		c.JSON(http.StatusOK, receipts)
	}
}

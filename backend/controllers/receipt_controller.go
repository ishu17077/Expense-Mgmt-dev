package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ishu17077/Expense-Mgmt-Odoo/database"
	"github.com/ishu17077/Expense-Mgmt-Odoo/helpers"
	"github.com/ishu17077/Expense-Mgmt-Odoo/models"
)

func GetReceipts() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		//Assume admin who can view all receipts;
		rows, err := database.DB.QueryContext(ctx, "SELECT * FROM receipts WHERE company_id = $1 ORDER BY created_at DESC", companyId)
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
				&receipt.Currency_code, &receipt.Created_at, &receipt.Updated_at, &receipt.Is_approved); err != nil {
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

func GetReceipt() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		var receiptId = c.Param("receipt_id")
		defer cancel()
		res := database.DB.QueryRowContext(ctx, "SELECT * FROM receipts WHERE id = ?", receiptId)
		if res.Err() != nil {
			c.JSON(http.StatusNoContent, gin.H{})
			return
		}
		var receipt models.Receipt

		if err := res.Scan(&receipt.ID, &receipt.Company_id, &receipt.From, &receipt.Time,
			&receipt.Category, &receipt.Paid_by, &receipt.Remarks, &receipt.Amount, &receipt.Status,
			&receipt.Currency_code, &receipt.Created_at, &receipt.Updated_at, &receipt.Is_approved); err != nil {
			log.Printf("Invalid record at %s", receiptId)
			// c.JSON(http.StatusInternalServerError, gin.H{"error": "Error parsing the records"})
			return
		}

		c.JSON(http.StatusOK, receipt)
	}
}

func CreateReceipt() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 20*time.Second)
		var receipt models.Receipt
		defer cancel()
		if err := c.BindJSON(&receipt); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Bad request!"})
			return
		}
		if validationErr := validate.Struct(&receipt); validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Bad request!"})
			return
		}
		receipt.Currency_code = helpers.CurrencyParser(*receipt.Currency_code).Code.ToString()
		receipt.Company_id = c.GetInt("company_id")
		receipt.From = c.GetInt("employee_id")
		receipt.Paid_by = c.GetInt("employee_id")
		receipt.Is_approved = false
		var err error
		*receipt.Time, err = time.Parse(time.RFC3339, receipt.Time.Format(time.RFC3339))
		defer cancel()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Time Format"})
			return
		}
		receipt.Created_at, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		receipt.Updated_at, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		receipt.Status = helpers.StatusParser(receipt.Status).ToString()
		var insertedId string
		//TODO: DO it in transaction
		err = database.DB.QueryRowContext(ctx, `INSERT INTO receipts(company_id, 
		from, time, category, paid_by, remarks, amount, status, currency_code, created_at, updated_at, is_approved) 
		VALUES($1,$2,$3,$4,$5,$6,$7,$8, $9, $10, $11, $12) RETURNING id`,
			receipt.Company_id, receipt.From, receipt.Time, receipt.Category, receipt.Paid_by, receipt.Remarks, receipt.Amount, receipt.Status,
			*receipt.Currency_code, receipt.Created_at, receipt.Updated_at, receipt.Is_approved).Scan(&insertedId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error inserting item"})
			return
		}
		go func() {
			if err := helpers.InitialReceiptRequests(&ctx, receipt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize request"})
				return
			}
		}()
		c.JSON(http.StatusOK, gin.H{"insertedId": insertedId})
	}
}

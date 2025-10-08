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

//! on request change fetch the receipt wit ID

func GetRequests() gin.HandlerFunc {
	return func(c *gin.Context) {
		//TODO: get auth data
		// empId := c.GetString("employee_id")
		// companyId := c.GetString("company_id")
		var ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
		//TODO: Impl access level based
		rows, err := database.DB.QueryContext(ctx, "SELECT * FROM requests -- WHERE company_id = $1 AND from = $2")
		defer cancel()
		defer rows.Close()

		if err != nil {
			log.Print(err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot get requests"})
			return
		}
		var requests []models.Request
		for rows.Next() {
			var request models.Request
			if err := rows.Scan(&request.ID, &request.To, &request.Status, &request.Receipt_id, &request.Updated_at, &request.Company_id, request.Company_id, request.Step_id); err != nil {
				continue
			}
			requests = append(requests, request)
		}
		c.JSON(http.StatusOK, requests)
	}
}

func GetRequest() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		requestId := c.Param("id")
		res := database.DB.QueryRowContext(ctx, "SELECT * FROM requests WHERE id = $1", requestId)
		defer cancel()

		if res.Err() != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot get the request"})
			return
		}
		var request models.Request

		if err := res.Scan(&request.ID, &request.To, &request.Status, &request.Receipt_id, &request.Updated_at, &request.Created_at, &request.Company_id, &request.Company_id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot parse request"})
			return
		}

		c.JSON(http.StatusOK, request)
	}
}

func UpdateRequestStatus() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		//AUth logic
		// employeeId := c.GetString("employee_id")
		// companyId := c.GetString("company_id")
		requestId := c.Param("id")
		var request models.Request
		defer cancel()
		if err := c.BindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Status Bad Request!"})
			return
		}

		if validationErr := validate.Struct(&request); validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Status Bad Request!"})
			return
		}
		request.Status = helpers.StatusParser(request.Status).ToString()
		res := database.DB.QueryRowContext(ctx, `WITH updated_request AS 
		( UPDATE requests SET status = $1 WHERE id = $2 RETURNING receipt_id )
    		SELECT  * FROM receipts WHERE id = (SELECT receipt_id FROM updated_request);`, request.Status, requestId)

		if res.Err() != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "No request with that id found"})
			return
		}

		var receipt models.Receipt

		if err := res.Scan(&receipt.ID, &receipt.Company_id, &receipt.From, &receipt.Time,
			&receipt.Category, &receipt.Paid_by, &receipt.Remarks, &receipt.Amount, &receipt.Status, &receipt.Currency_code,
			&receipt.Created_at, &receipt.Updated_at, &receipt.Is_approved, &receipt.Current_step_id, &receipt.Reason); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot get receipt for that request"})
			return
		}
		go func(receipt models.Receipt) {
			helpers.OnRequestStateChange(receipt)
		}(receipt)

		c.JSON(http.StatusOK, nil)
	}

}

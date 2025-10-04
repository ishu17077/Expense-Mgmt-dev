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

// @ishu17077 @depricated This should be changed
const userId = ""
const companyId = ""

func GetEmployee() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		//TODO: Impl
		// userId := c.GetString("user_id")
		// companyId := c.GetString("company_id")

		row := database.DB.QueryRowContext(ctx, "SELECT * FROM employees WHERE company_id = $1 AND employee_id = $2", userId, companyId)
		defer cancel()
		if row.Err() != nil {
			log.Print(row.Err().Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server error"})
			return
		}
		var employee models.Employee
		if err := row.Scan(&employee.ID, &employee.Name, &employee.Email, nil, &employee.Company_id, &employee.Designation, &employee.Access_level); err != nil {
			log.Print(err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server error"})
			return
		}

		c.JSON(http.StatusOK, employee)
	}
}

func GetEmployees() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		//TODO: Impl Do access according to users access level
		rows, err := database.DB.QueryContext(ctx, "SELECT * FROM employees WHERE company_id = $1", companyId)
		defer cancel()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server error"})
			return
		}
		var employees []models.Employee
		for rows.Next() {
			var employee models.Employee
			if err := rows.Scan(&employee.ID, &employee.Name, &employee.Email, nil, &employee.Company_id, &employee.Designation, &employee.Access_level); err != nil {
				log.Print(err.Error())
				continue
			}
			employees = append(employees, employee)
		}

		c.JSON(http.StatusOK, employees)
	}
}


package controllers

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/ishu17077/Expense-Mgmt-Odoo/database"
	"github.com/ishu17077/Expense-Mgmt-Odoo/helpers"
	"github.com/ishu17077/Expense-Mgmt-Odoo/models"
)

var validate *validator.Validate = validator.New()

// @ishu17077 @depricated This should be changed
const employee_id = ""
const companyId = ""

func GetEmployee() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		//TODO: Impl
		// employeeId := c.GetString("employee_id")
		// companyId := c.GetString("company_id")

		row := database.DB.QueryRowContext(ctx, "SELECT * FROM employees WHERE company_id = $1 AND employee_id = $2", companyId, employee_id)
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
		if employees == nil {
			c.JSON(http.StatusOK, []any{})
		}

		c.JSON(http.StatusOK, employees)
	}
}

func CreateEmployee() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		var employee models.Employee
		defer cancel()
		if err := c.BindJSON(&employee); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Bad Request"})
			return
		}
		if validationErr := validate.Struct(&employee); validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Error()})
			return
		}
		//! May introduce initialization to employee if unknown type is provided
		employee.Access_level = helpers.AccessLevelParser(*employee.Access_level).ToString()
		employee.Created_at, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		employee.Updated_at, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

		var insertedId string
		err := database.DB.QueryRowContext(ctx, `INSERT INTO employees(name, email, company_id, designation, access_level, created_at, updated_at) 
		VALUES($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			*employee.Name, *employee.Email, *employee.Company_id, *employee.Designation, strings.ToUpper(*employee.Access_level), employee.Created_at, employee.Updated_at).Scan(&insertedId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"insertedId": insertedId})
	}
}

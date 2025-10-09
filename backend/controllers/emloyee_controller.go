package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/ishu17077/Expense-Mgmt-Odoo/database"
	"github.com/ishu17077/Expense-Mgmt-Odoo/helpers"
	"github.com/ishu17077/Expense-Mgmt-Odoo/models"
)

var validate *validator.Validate = validator.New()

// @ishu17077 @depricated This should be changed
const employeeId = ""
const companyId = ""

func GetEmployee() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		//TODO: Impl access levels
		employeeId := c.GetString("employee_id")
		companyId := c.GetString("company_id")

		row := database.DB.QueryRowContext(ctx, "SELECT * FROM employees INNER JOIN ON companies.id = employees.company_id WHERE company_id = $1 AND employee_id = $2", companyId, employeeId)
		defer cancel()
		if row.Err() != nil {
			log.Print(row.Err().Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server error"})
			return
		}
		var employee models.Employee
		var company models.Company
		if err := row.Scan(&employee.ID, &employee.Name, &employee.Email, &employee.Company_id, &employee.Designation,
			&employee.Role, &employee.Updated_at, &employee.Created_at, &employee.User_id, &company.ID, &company.Name,
			&company.Address, &company.Currency_code, &company.Created_at, &company.Updated_at, &company.Is_active); err != nil {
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
		companyId := c.GetString("company_id")
		rows, err := database.DB.QueryContext(ctx, "SELECT * FROM employees WHERE company_id = $1", companyId)
		defer cancel()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server error"})
			return
		}
		var employees []models.Employee
		for rows.Next() {
			var employee models.Employee
			if err := rows.Scan(&employee.ID, &employee.Name, &employee.Email, nil, &employee.Company_id, &employee.Designation, &employee.Role); err != nil {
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
		companyId := c.GetString("company_id")
		role := helpers.RoleParser(c.GetString("role"))
		defer cancel()
		if role != helpers.ADMIN {
			c.JSON(http.StatusForbidden, gin.H{"error": "You must be an admin to make changes"})
			return
		}
		var employee models.Employee

		if err := c.BindJSON(&employee); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Bad Request"})
			return
		}
		if validationErr := validate.Struct(&employee); validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Error()})
			return
		}
		if helpers.RoleParser(*employee.Role) == helpers.ADMIN {
			c.JSON(http.StatusNotAcceptable, gin.H{"error": "Cannot have more than one admins"})
		}

		//! May introduce initialization to employee if unknown type is provided
		employee.Role = helpers.RoleParser(*employee.Role).ToString()
		employee.Created_at, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		employee.Updated_at, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

		var insertedId string
		err := database.DB.QueryRowContext(ctx, `INSERT INTO employees(name, email, company_id, designation, access_level, created_at, updated_at) 
		VALUES($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			*employee.Name, *employee.Email, companyId, *employee.Designation, *employee.Role, employee.Created_at, employee.Updated_at).Scan(&insertedId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"insertedId": insertedId})
	}
}

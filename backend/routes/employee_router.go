package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ishu17077/Expense-Mgmt-Odoo/controllers"
)

func EmployeeRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/employee", controllers.GetEmployee())
	//TODO: Admin/Manager funcs
	incomingRoutes.GET("/employees", controllers.GetEmployees())
	incomingRoutes.POST("/employee", controllers.CreateEmployee())
	// incomingRoutes.PATCH("/employee", controllers.UpdateEmployee())
}

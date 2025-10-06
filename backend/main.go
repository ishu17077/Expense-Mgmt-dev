package main

import (
	"github.com/gin-gonic/gin"
	"github.com/ishu17077/Expense-Mgmt-Odoo/routes"
)

func main() {
	//TODO: Impl LogFile
	router := gin.New()
	//TODO: Impl Logger
	router.Use(gin.Logger())
	router.SetTrustedProxies([]string{"127.0.0.1", "localhost", "192.168.232.61"}) //! Remember to change this
	routes.EmployeeRoutes(router)
	routes.ReceiptRoutes(router)
	router.Run(":8080")

}

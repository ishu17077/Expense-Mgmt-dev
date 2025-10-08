package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ishu17077/Expense-Mgmt-Odoo/controllers"
)

func ReceiptRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/receipts", controllers.GetReceipts())
	incomingRoutes.GET("/receipts/:receipt_id", controllers.GetReceipt())
	incomingRoutes.POST("/receipts", controllers.CreateReceipt())
	
}

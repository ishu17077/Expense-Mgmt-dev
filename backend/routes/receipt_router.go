package routes

import "github.com/gin-gonic/gin"

func receiptRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/receipts", controllers.GetReceipts())
	incomingRoutes.POST("/receipts", controllers.PostReceipts())

}

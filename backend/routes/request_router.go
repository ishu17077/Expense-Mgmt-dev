package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ishu17077/Expense-Mgmt-Odoo/controllers"
)

func RequestRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/requests", controllers.GetRequests())
	incomingRoutes.GET("/requests/:request_id", controllers.GetRequest())
	incomingRoutes.PATCH("/requests/:request_id", controllers.UpdateRequestStatus())
}

package routes

import "github.com/gin-gonic/gin"

func employeeRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/employee", controllers.GetEmployee())
	incomingRoutes.POST("/employee", controllers.CreateEmployee())
	incomingRoutes.PATCH("/employee", controllers.UpdateEmployee())

}

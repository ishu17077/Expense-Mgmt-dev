 package main

import (
	"github.com/gin-gonic/gin"
	"github.com/ishu17077/Mock_Project/backend/routes"
)

func main() {
	router := gin.New()
	router.Use(gin.Logger())
	router.SetTrustedProxies([]string{"127.0.0.1", "localhost", "192.168.232.61"}) //! Remember to change this
	routes.TodoRoutes(router)
	router.Run(":8080")

}


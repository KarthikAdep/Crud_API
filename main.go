


package main

import (
	"Crud_API/config"
	
	"Crud_API/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	config.ConnectDB()
	routes.UserRoutes(r)

	r.Run(":8080")
}


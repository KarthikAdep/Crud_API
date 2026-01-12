package routes

import (
	"Crud_API/handlers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.Engine) {
	router.GET("/users", handlers.GetUsers)
	router.GET("/users/:id", handlers.GetUserByID)   // GET single user
	router.POST("/users", handlers.CreateUser)
	router.PUT("/users/:id", handlers.UpdateUser)
	router.DELETE("/users/:id", handlers.DeleteUser)
}

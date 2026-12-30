package routes

import (
	"houshold/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {

	userGroup := server.Group("/users")
	userGroup.POST("/register", Register)
	userGroup.GET("/verify", VerifyEmail)
	userGroup.POST("/login", Login)

	server.GET("/trash/get-all", GetAll)
	authGroup := server.Group("/trash")
	authGroup.Use(middleware.Authenticate)
	authGroup.POST("/subscribe", SubscribeUserForTrash)
}

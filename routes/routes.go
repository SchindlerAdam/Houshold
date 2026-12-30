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

	meGroup := userGroup.Group("/me")
	meGroup.Use(middleware.Authenticate)
	meGroup.GET("", GetMe)
	meGroup.GET("/avatar", GetAvatar)
	meGroup.PUT("/avatar", UploadAvatar)
	meGroup.DELETE("/avatar", DeleteAvatar)
	meGroup.PUT("/password", ChangePassword)

	server.GET("/trash/get-all", GetAll)
	authGroup := server.Group("/trash")
	authGroup.Use(middleware.Authenticate)
	authGroup.POST("/subscribe", SubscribeUserForTrash)
	authGroup.GET("/subscriptions", GetMySubscriptions)
	authGroup.PUT("/subscriptions", ReplaceMySubscriptions)
}

package routes

import (
	"gin-user-manager/controllers"
	"gin-user-manager/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
		}

		users := api.Group("/users")
		users.Use(middleware.JWTAuthMiddleware())
		{
			users.GET("/me", controllers.GetCurrentUser)
			users.GET("/", controllers.GetAllUsers)
			users.GET("/:id", controllers.GetUser)
			users.PUT("/", controllers.UpdateUser)
			users.DELETE("/:id", controllers.DeleteUser)
		}
	}

	return r
}

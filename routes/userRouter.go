package routes

import (
	"github.com/gin-gonic/gin"
	controllers "github.com/s41wanchana/golang-auth-project/controllers"
	middlewares "github.com/s41wanchana/golang-auth-project/middlewares"
)

func UserRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.Use(middlewares.Authenticate())
	incomingRoutes.GET("users", controllers.GetUsers())
	incomingRoutes.GET("users/:user_id", controllers.GetUser())
}

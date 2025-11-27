package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kingpta/golang-crud/handlers"
	//  "github.com/kingpta/golang-crud/middleware"
)

func AuthRouter(incomingRoutes *gin.Engine) {
	// incomingRoutes.Use(middleware.Authenticate())
	incomingRoutes.POST("users/signup", handlers.SignUp())
	incomingRoutes.POST("users/login", handlers.Login())
}
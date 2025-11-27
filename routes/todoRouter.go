package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kingpta/golang-crud/handlers"
	// "github.com/kingpta/golang-crud/middleware"

)

func TodoRouter(incomingRoutes *gin.Engine) {

	// incomingRoutes.Use(middleware.Authenticate())

	incomingRoutes.GET("/todo", handlers.GetTodos())
	incomingRoutes.GET("/todo/:todoId", handlers.GetTodo())
	incomingRoutes.POST("/todo", handlers.CreateTodo())
	incomingRoutes.PUT("/todo/:todoId", handlers.UpdateTodo())
	incomingRoutes.DELETE("/todo/:todoId", handlers.DeleteTodo())
}

package main

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/kingpta/golang-crud/database"
	"github.com/kingpta/golang-crud/handlers"
	"github.com/kingpta/golang-crud/routes"
	"github.com/kingpta/golang-crud/config"
)

func main() {
	 config.LoadEnv()

	// client := database.ConnectDB()
	// database.TodoCollection = database.OpenCollection(client, "todos")

	client := database.ConnectDB()

// set global Client
database.Client = client

// initialize collections
database.TodoCollection = database.OpenCollection(client, "todos")
handlers.InitUserCollection()
handlers.InitTodoCollection()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	router := gin.New()
	router.Use(gin.Logger())

	// Auth
	routes.AuthRouter(router)

	// Todo
	routes.TodoRouter(router)

	router.GET("/api-1", func(c *gin.Context) {
		c.JSON(200, gin.H{"success": "Access granted for api-1"})
	})

	router.GET("/api-2", func(c *gin.Context) {
		c.JSON(200, gin.H{"success": "Access granted for api-2"})
	})

	router.Run(":" + port)
}

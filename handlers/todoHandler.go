package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	// helper "github.com/kingpta/golang-crud/helpers"
	"github.com/kingpta/golang-crud/models"
	// "golang.org/x/crypto/bcrypt"

	"github.com/kingpta/golang-crud/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// var TodoCollection *mongo.Collection = database.OpenCollection(database.Client, "todo")
var TodoCollection *mongo.Collection

func InitTodoCollection() {
    TodoCollection = database.OpenCollection(database.Client, "todos")
}

var validate =  validator.New()

func GetTodos() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		cursor, err := TodoCollection.Find(ctx, bson.M{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch todos"})
			return
		}

		var todos []models.Todo
		if err := cursor.All(ctx, &todos); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not decode todos"})
			return
		}

		c.JSON(http.StatusOK, todos)
	}
}


func GetTodo() gin.HandlerFunc {
	return func(c *gin.Context) {
		todoId := c.Param("todoId")

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var todo models.Todo
		err := TodoCollection.FindOne(ctx, bson.M{"todo_id": todoId}).Decode(&todo)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}

		c.JSON(http.StatusOK, todo)
	}
}

func CreateTodo() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var todo models.Todo

		// Bind JSON
		if err := c.BindJSON(&todo); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate body
		if err := validate.Struct(todo); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		todo.ID = primitive.NewObjectID()
		todo.TodoId = todo.ID.Hex()

		_, err := TodoCollection.InsertOne(ctx, todo)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create todo"})
			return
		}

		c.JSON(http.StatusCreated, todo)
	}
}
func MarkAsComplete() {}
func UpdateTodo() gin.HandlerFunc {
	return func(c *gin.Context) {
		todoId := c.Param("todoId")

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var body struct {
			Title   string `json:"title" validate:"omitempty,min=2,max=100"`
			Details string `json:"details" validate:"omitempty,min=2,max=200"`
		}

		if err := c.BindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		if err := validate.Struct(body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		updateFields := bson.M{}
		if body.Title != "" {
			updateFields["title"] = body.Title
		}
		if body.Details != "" {
			updateFields["details"] = body.Details
		}

		if len(updateFields) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No fields to update"})
			return
		}

		update := bson.M{"$set": updateFields}

		_, err := TodoCollection.UpdateOne(ctx, bson.M{"todo_id": todoId}, update)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update todo"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Todo updated successfully"})
	}
}


func DeleteTodo() gin.HandlerFunc {
	return func(c *gin.Context) {
		todoId := c.Param("todoId")

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		_, err := TodoCollection.DeleteOne(ctx, bson.M{"todo_id": todoId})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete todo"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Todo deleted successfully"})
	}
}
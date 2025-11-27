package handlers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	// "github.com/go-playground/validator/v10"

	"github.com/kingpta/golang-crud/database"
	"github.com/kingpta/golang-crud/utils"
	"github.com/kingpta/golang-crud/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var userCollection *mongo.Collection

func InitUserCollection() {
    userCollection = database.OpenCollection(database.Client, "user")
}


func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func SignUp() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var user models.User
		if err := c.BindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := validate.Struct(user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		emailCount, err := userCollection.CountDocuments(ctx, bson.M{"email": user.Email})
		if err != nil {
			log.Println("count email error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
			return
		}
		if emailCount > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email already exists"})
			return
		}

		phoneCount, err := userCollection.CountDocuments(ctx, bson.M{"phone": user.Phone})
		if err != nil {
			log.Println("count phone error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
			return
		}
		if phoneCount > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "phone already exists"})
			return
		}

		if user.Password == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "password required"})
			return
		}
		hashed := helpers.HashPassword(*user.Password)
		user.Password = &hashed

		user.ID = primitive.NewObjectID()
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()

		if _, err := userCollection.InsertOne(ctx, user); err != nil {
			log.Println("insert user error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
	}
}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var payload models.User
		var foundUser models.User

		if err := c.BindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		err := userCollection.FindOne(ctx, bson.M{"email": payload.Email}).Decode(&foundUser)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email or password incorrect"})
			return
		}

		valid, msg := helpers.VerifyPassword(ptrToString(payload.Password), ptrToString(foundUser.Password))
		if !valid {
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}

		token, refreshToken, genErr := helpers.GenerateAllTokens(
			ptrToString(foundUser.Email),
			ptrToString(foundUser.FirstName),
			ptrToString(foundUser.LastName),
			foundUser.ID.Hex(),
		)
		if genErr != nil {
			log.Println("generate token error:", genErr)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate tokens"})
			return
		}

		if err := helpers.UpdateAllTokens(token, refreshToken, foundUser.ID.Hex(), userCollection); err != nil {
			log.Println("update tokens error:", err)
		}

		foundUser.Password = nil

		c.JSON(http.StatusOK, gin.H{
			"message":       "login successful",
			"token":         token,
			"refresh_token": refreshToken,
			"user":          foundUser,
		})
	}
}

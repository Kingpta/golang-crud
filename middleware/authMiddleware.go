package middleware

import(
	"github.com/gin-gonic/gin"
	"net/http"
	"github.com/dgrijalva/jwt-go"
	// "github.com/kingpta/golang-crud/models"
	 "github.com/kingpta/golang-crud/config"

)

func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientToken := c.GetHeader("Authorization")

		if clientToken == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(clientToken, func(token *jwt.Token) (interface{}, error) {
			return []byte(config.GetJwtSecret()), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// func GetJwtSecret() {
// 	panic("unimplemented")
// }

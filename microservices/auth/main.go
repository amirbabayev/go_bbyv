package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("dev_secret")

type User struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

var users = map[string]string{}

func main() {
	r := gin.Default()

	
	r.POST("/register", func(c *gin.Context) {
		var u User
		if err := c.BindJSON(&u); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}
		if _, exists := users[u.Email]; exists {
			c.JSON(http.StatusConflict, gin.H{"error": "already exists"})
			return
		}
		users[u.Email] = u.Password
		c.JSON(http.StatusCreated, gin.H{"ok": true})
	})

	
	r.POST("/login", func(c *gin.Context) {
		var u User
		if err := c.BindJSON(&u); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}
		pass, ok := users[u.Email]
		if !ok || pass != u.Password {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid creds"})
			return
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub":   u.Email,
			"exp":   time.Now().Add(24 * time.Hour).Unix(),
			"email": u.Email,
		})
		ss, _ := token.SignedString(jwtSecret)
		c.JSON(http.StatusOK, gin.H{"token": ss})
	})

	r.Run(":3001")
}

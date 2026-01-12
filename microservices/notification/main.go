package main

import (
	"net/http"
	"os"
	"fmt"

	"github.com/gin-gonic/gin"
)

type Notification struct {
	OrderID int `json:"order_id"`
	Status string `json:status"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3005"
	}
	r := gin.Default()

	r.POST ("/notify", func(c *gin.Context){
		var n Notification
		if err := c.BindJSON(&n); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input" })
			return
		}
		fmt.Printf("Notification: order %d is %s\n", n.OrderID, n.Status)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}) 
	r.Run(":" + port)
}

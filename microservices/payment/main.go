package main

import (
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type PaymentRequest struct {
	OrderID int     `json:"order_id"`
	Amount  float64 `json:"amount"`
}

type PaymentResponse struct {
	OrderID int    `json:"order_id"`
	Status  string `json:"status"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3004"
	}

	rand.Seed(time.Now().UnixNano())
	r := gin.Default()

	r.POST("/pay", func(c *gin.Context) {
		var req PaymentRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}

		status := "failed"
		if rand.Intn(2) == 0 {
			status = "succeeded"
		}

		c.JSON(http.StatusOK, PaymentResponse{
			OrderID: req.OrderID,
			Status:  status,
		})
	})

	r.Run(":" + port)
}

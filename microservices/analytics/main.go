package main

import (
	"net/http"
	"os"
	"sync"

	"github.com/gin-gonic/gin"
)

type Metrics struct {
	TotalOrders   int `json:"total_orders"`
	SuccessPay    int `json:"success_pay"`
	FailedPay     int `json:"failed_pay"`
	Notifications int `json:"notifications"`
}

var metrics = Metrics{}
var mu sync.Mutex

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3006"
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	r.SetTrustedProxies([]string{"127.0.0.1"})

	r.GET("/analytics", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, metrics)
	})

	r.POST("/analytics/event", func(c *gin.Context) {
		var input struct {
			Type string `json:"type"`
		}
		if err := c.BindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}
		mu.Lock()
		switch input.Type {
		case "order_created":
			metrics.TotalOrders++
		case "payment_succeeded":
			metrics.SuccessPay++
		case "payment_failed":
			metrics.FailedPay++
		case "notification_sent":
			metrics.Notifications++
		}
		mu.Unlock()

		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	r.Run(":" + port)
}

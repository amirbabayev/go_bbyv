package main

import (
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
)

var rates = map[string]float64{
	"USD": 1.0,
	"EUR": 0.92,
	"GBP": 0.80,
	"JPY": 149.50,
	"AZN": 1.70,
	"TRY": 33.20,
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3007"
	}

	r := gin.Default()

	r.GET("/convert", func(c *gin.Context) {
		from := c.Query("from")
		to := c.Query("to")
		amountStr := c.Query("amount")

		if from == "" || to == "" || amountStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "from, to and amount required"})
			return
		}

		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid amount"})
			return
		}

		fromRate, ok1 := rates[from]
		toRate, ok2 := rates[to]
		if !ok1 || !ok2 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported currency"})
			return
		}

		usd := amount / fromRate
		converted := usd * toRate

		c.JSON(http.StatusOK, gin.H{
			"from":      from,
			"to":        to,
			"amount":    amount,
			"converted": converted,
			"rate":      toRate / fromRate,
			"success":   true,
		})
	})

	r.Run(":" + port)
}

package main

import (
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Product struct {
	ID    int     `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price"`
}

var products = []Product{}
var nextID = 1

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}

	r := gin.Default()

	
	r.GET("/products", func(c *gin.Context) {
		c.JSON(http.StatusOK, products)
	})


	r.POST("/products", func(c *gin.Context) {
		var p Product
		if err := c.BindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}
		p.ID = nextID
		nextID++
		products = append(products, p)
		c.JSON(http.StatusCreated, p)
	})

	
	r.GET("/products/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		for _, p := range products {
			if p.ID == id {
				c.JSON(http.StatusOK, p)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	r.Run(":" + port)
}
																
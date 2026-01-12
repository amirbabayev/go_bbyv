package main

import (
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Order struct {
	ID			int 	`json:"id"`
	ProductID	int 	`json:"product_id"`
	Quantity 	int		`json:"quantity"`
	Status 		string 	`json:"status"`
}
var orders = []Order{}
var nextOrderID = 1 

func main() {
	port := os.Getenv("PORT")
	if port == " " {
		port = "3003"
	}

	r := gin.Default ()

	r.POST("/orders", func (c *gin.Context) {
		var o Order 
		if err := c.BindJSON(&o); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return 
		}

		o.ID  = nextOrderID
		nextOrderID++
		o.Status = "pending"
		orders = append(orders, o)

		c.JSON(http.StatusCreated, o)
	})

	r.GET("/orders", func (c *gin.Context)  {
		c.JSON(http.StatusOK, orders)
	})

	r.GET("/orders/:id", func(c *gin.Context) {
		id, _:= strconv.Atoi(c.Param("id"))
		for _, o := range orders {
			if o.ID == id {
				c.JSON(http.StatusOK, o)
				return
			}
		}
		c.JSON (http.StatusNotFound, gin.H{"error": "not found"})
	})
	r.Run (":" + port)
}
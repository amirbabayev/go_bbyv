package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

const orderHTML = `
<!DOCTYPE html>
<html lang="ru" data-bs-theme="dark">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Order Service</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.10.0/font/bootstrap-icons.css">
    <style>
        body { background-color: #0d1117; color: #c0caf5; padding-top: 50px; }
        .order-card { background-color: #161b22; border: 1px solid #30363d; }
        .table { --bs-table-bg: transparent; }
    </style>
</head>
<body>
    <div class="container">
        <div class="row justify-content-center">
            <div class="col-md-8">
                <h2 class="mb-4 text-center text-primary"><i class="bi bi-cart-check"></i> Order Management</h2>
                
                <div class="card order-card mb-4 shadow">
                    <div class="card-header border-bottom border-secondary">Create New Order</div>
                    <div class="card-body">
                        <div class="row g-3">
                            <div class="col-md-5">
                                <label class="form-label">Product ID</label>
                                <input type="number" id="prodId" class="form-control" placeholder="e.g. 101">
                            </div>
                            <div class="col-md-5">
                                <label class="form-label">Quantity</label>
                                <input type="number" id="qty" class="form-control" placeholder="e.g. 2">
                            </div>
                            <div class="col-md-2 d-flex align-items-end">
                                <button class="btn btn-primary w-100" onclick="createOrder()">Add</button>
                            </div>
                        </div>
                    </div>
                </div>

                <div class="card order-card shadow">
                    <div class="card-header border-bottom border-secondary">Recent Orders</div>
                    <div class="card-body p-0">
                        <table class="table table-dark table-hover mb-0">
                            <thead>
                                <tr>
                                    <th>ID</th>
                                    <th>Product ID</th>
                                    <th>Quantity</th>
                                    <th>Status</th>
                                </tr>
                            </thead>
                            <tbody id="orderTable">
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        async function createOrder() {
            const product_id = parseInt(document.getElementById('prodId').value);
            const quantity = parseInt(document.getElementById('qty').value);

            if (!product_id || !quantity) return alert("Fill all fields!");

            await fetch('/orders', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ product_id, quantity })
            });
            
            fetchOrders();
        }

        async function fetchOrders() {
            try {
                const res = await fetch('/orders');
                const data = await res.json();
                const tableBody = document.getElementById('orderTable');
                
                let html = "";
                data.forEach(o => {
                    html += "<tr>" +
                        "<td>#" + o.id + "</td>" +
                        "<td>" + o.product_id + "</td>" +
                        "<td>" + o.quantity + "</td>" +
                        "<td><span class='badge bg-warning text-dark'>" + o.status + "</span></td>" +
                    "</tr>";
                });
                tableBody.innerHTML = html;
            } catch (e) { console.error(e); }
        }

        setInterval(fetchOrders, 2000);
        fetchOrders();
    </script>
</body>
</html>
`

type Order struct {
	ID        int    `json:"id"`
	ProductID int    `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Status    string `json:"status"`
}

var (
	orders      = []Order{}
	nextOrderID = 1
	mu          sync.Mutex
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}

	r := gin.Default()

	
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, orderHTML)
	})

	
	r.POST("/create", func(c *gin.Context) {
		var o Order
		if err := c.BindJSON(&o); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}
		mu.Lock()
		o.ID = nextOrderID
		nextOrderID++
		o.Status = "pending"
		orders = append(orders, o)
		mu.Unlock()

		c.JSON(http.StatusCreated, o)
	})

	
	r.GET("/list", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, orders)
	})

	r.GET("/item/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		mu.Lock()
		defer mu.Unlock()
		for _, o := range orders {
			if o.ID == id {
				c.JSON(http.StatusOK, o)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	fmt.Printf("Order Service launched on :%s\n", port)
	r.Run(":" + port)
}
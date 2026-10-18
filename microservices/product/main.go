package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

type Product struct {
	ID    int     `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price"`
}

var (
	products = []Product{}
	nextID   = 1
	mu       sync.Mutex
)

const productHTML = `
<!DOCTYPE html>
<html lang="en" data-bs-theme="dark">
<head>
    <meta charset="UTF-8">
    <title>Product Management</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.10.0/font/bootstrap-icons.css">
    <style>
        body { background-color: #0d1117; color: #c0caf5; padding-top: 50px; }
        .product-card { background-color: #161b22; border: 1px solid #30363d; border-radius: 10px; transition: 0.3s; }
        .product-card:hover { transform: translateY(-5px); border-color: #58a6ff; }
    </style>
</head>
<body>
    <div class="container">
        <div class="row">
            <div class="col-md-4">
                <div class="card product-card p-4 shadow mb-4">
                    <h4 class="mb-3 text-primary"><i class="bi bi-plus-square"></i> Add Product</h4>
                    <div class="mb-3">
                        <label class="form-label small">Product Title</label>
                        <input type="text" id="pTitle" class="form-control" placeholder="e.g. MacBook M1">
                    </div>
                    <div class="mb-3">
                        <label class="form-label small">Price ($)</label>
                        <input type="number" id="pPrice" class="form-control" placeholder="999.99">
                    </div>
                    <button class="btn btn-primary w-100" onclick="addProduct()">Save Product</button>
                </div>
            </div>

            <div class="col-md-8">
                <div class="d-flex justify-content-between align-items-center mb-4">
                    <h3><i class="bi bi-grid-3x3-gap"></i> Catalog</h3>
                    <span class="badge bg-info text-dark" id="prodCount">0 Items</span>
                </div>
                <div class="row" id="productGrid">
                    </div>
            </div>
        </div>
    </div>

    <script>
        async function addProduct() {
            const title = document.getElementById('pTitle').value;
            const price = parseFloat(document.getElementById('pPrice').value);

            if (!title || !price) return alert("Please fill title and price");

            await fetch('/products', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ title, price })
            });

            document.getElementById('pTitle').value = '';
            document.getElementById('pPrice').value = '';
            fetchProducts();
        }

        async function fetchProducts() {
            try {
                const res = await fetch('/products');
                const data = await res.json();
                const grid = document.getElementById('productGrid');
                const countBadge = document.getElementById('prodCount');
                
                countBadge.innerText = data.length + ' Items';
                
                let html = "";
                data.forEach(p => {
                    html += '<div class="col-md-6 mb-3">' +
                                '<div class="card product-card p-3 shadow-sm">' +
                                    '<div class="d-flex justify-content-between">' +
                                        '<div>' +
                                            '<h5 class="mb-1 text-white">' + p.title + '</h5>' +
                                            '<span class="text-muted small">SKU: #' + p.id + '</span>' +
                                        '</div>' +
                                        '<h4 class="text-success">$' + p.price + '</h4>' +
                                    '</div>' +
                                '</div>' +
                            '</div>';
                });
                grid.innerHTML = html;
            } catch (e) { console.error(e); }
        }

        setInterval(fetchProducts, 3000);
        fetchProducts();
    </script>
</body>
</html>
`

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, productHTML)
	})

	// Get all products
	r.GET("/products", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, products)
	})

	// Creating a Product
	r.POST("/products", func(c *gin.Context) {
		var p Product
		if err := c.BindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}

		mu.Lock()
		p.ID = nextID
		nextID++
		products = append(products, p)
		mu.Unlock()

		c.JSON(http.StatusCreated, p)
	})

	//Get Single Product
	r.GET("/products/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		mu.Lock()
		defer mu.Unlock()
		for _, p := range products {
			if p.ID == id {
				c.JSON(http.StatusOK, p)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	fmt.Printf("Product Service is running on http://localhost:%s\n", port)
	r.Run(":" + port)
}

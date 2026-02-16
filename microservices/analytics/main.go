package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"

	"github.com/gin-gonic/gin"
)

// saving the html in a variable. No external files.
const dashboardHTML = `
<!DOCTYPE html>
<html lang="eng"> data-theme="dark">
<head>
    <meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go Analytics Dashboard</title>
	<link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
	<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.10.0/font/bootstrap-icons.css">

   <style>
        body { background-color: #0d1117; } /* Dark background like GitHub */
        .card { transition: transform 0.2s; }
        .card:hover { transform: translateY(-5px); }
    </style>
</head>
<body>

    <nav class="navbar navbar-expand-lg navbar-dark bg-primary mb-4 shadow">
        <div class="container">
            <a class="navbar-brand fw-bold" href="#">
                <i class="bi bi-bar-chart-fill"></i> Go Analytics Dashboard
            </a>
            <span class="navbar-text text-light opacity-75">
                Powered by Gin & Bootstrap
            </span>
        </div>
    </nav>

    <div class="container">
        
        <div class="row g-4 mb-5">
            <div class="col-md-3 col-sm-6">
                <div class="card text-center h-100 border-primary shadow-sm">
                    <div class="card-header bg-primary text-white">Orders</div>
                    <div class="card-body">
                        <h1 class="display-4 fw-bold text-primary" id="total_orders">0</h1>
                        <p class="text-muted small">Total volume</p>
                    </div>
                </div>
            </div>

            <div class="col-md-3 col-sm-6">
                <div class="card text-center h-100 border-success shadow-sm">
                    <div class="card-header bg-success text-white">Success Pay</div>
                    <div class="card-body">
                        <h1 class="display-4 fw-bold text-success" id="success_pay">0</h1>
                        <p class="text-muted small">Completed</p>
                    </div>
                </div>
            </div>

            <div class="col-md-3 col-sm-6">
                <div class="card text-center h-100 border-danger shadow-sm">
                    <div class="card-header bg-danger text-white">Failed Pay</div>
                    <div class="card-body">
                        <h1 class="display-4 fw-bold text-danger" id="failed_pay">0</h1>
                        <p class="text-muted small">Rejected</p>
                    </div>
                </div>
            </div>

            <div class="col-md-3 col-sm-6">
                <div class="card text-center h-100 border-warning shadow-sm">
                    <div class="card-header bg-warning text-dark">Notifications</div>
                    <div class="card-body">
                        <h1 class="display-4 fw-bold text-warning" id="notifications">0</h1>
                        <p class="text-muted small">Sent emails</p>
                    </div>
                </div>
            </div>
        </div>

        <div class="card shadow">
            <div class="card-header fw-bold">
                <i class="bi bi-joystick"></i> Event Simulator
            </div>
            <div class="card-body">
                <div class="d-flex flex-wrap gap-2 justify-content-center">
                    <button class="btn btn-outline-primary btn-lg" onclick="send('order_created')">
                        <i class="bi bi-cart-plus"></i> New Order
                    </button>
                    <button class="btn btn-outline-success btn-lg" onclick="send('payment_succeeded')">
                        <i class="bi bi-check-circle"></i> Pay Success
                    </button>
                    <button class="btn btn-outline-danger btn-lg" onclick="send('payment_failed')">
                        <i class="bi bi-x-circle"></i> Pay Fail
                    </button>
                    <button class="btn btn-outline-warning btn-lg" onclick="send('notification_sent')">
                        <i class="bi bi-bell"></i> Notify
                    </button>
                </div>
            </div>
        </div>

    </div>

    <script>
        async function update() {
            try {
                let res = await fetch('/analytics');
                if (!res.ok) return;
                let data = await res.json();
                
                document.getElementById('total_orders').innerText = data.total_orders;
                document.getElementById('success_pay').innerText = data.success_pay;
                document.getElementById('failed_pay').innerText = data.failed_pay;
                document.getElementById('notifications').innerText = data.notifications;
            } catch(e) { console.error(e); }
        }

        async function send(type) {

            await fetch('/analytics/event', { 
                method: 'POST', 
                body: JSON.stringify({type}), 
                headers: {'Content-Type': 'application/json'} 
            });
            update();
        }

        setInterval(update, 2000); // Обновляем каждые 2 сек
        update(); // И сразу при загрузке
    </script>
</body>
</html>
`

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

	// Main route: serve HTML from variable
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, dashboardHTML)
	})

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

	fmt.Printf("Server is launched -> http://localhost:%s\n", port)
	r.Run(":" + port)
}

package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"

	"github.com/gin-gonic/gin"
)

const dashboardHTML = `
<!DOCTYPE html>
<html lang="en" data-bs-theme="dark">
<head>
    <meta charset="UTF-8">
    <title>Go Analytics Dashboard</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.10.0/font/bootstrap-icons.css">
    <style>
        body { background-color: #0d1117; }
        .card { transition: transform 0.2s; }
        .card:hover { transform: translateY(-5px); }
    </style>
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-primary mb-4 shadow">
        <div class="container">
            <a class="navbar-brand fw-bold" href="#"><i class="bi bi-bar-chart-fill"></i> Analytics Dashboard</a>
        </div>
    </nav>

    <div class="container">
        <div class="row g-4 mb-5">
            <div class="col-md-3"><div class="card text-center border-primary shadow-sm"><div class="card-header bg-primary text-white">Orders</div><div class="card-body"><h1 class="display-4 fw-bold text-primary" id="total_orders">0</h1></div></div></div>
            <div class="col-md-3"><div class="card text-center border-success shadow-sm"><div class="card-header bg-success text-white">Success</div><div class="card-body"><h1 class="display-4 fw-bold text-success" id="success_pay">0</h1></div></div></div>
            <div class="col-md-3"><div class="card text-center border-danger shadow-sm"><div class="card-header bg-danger text-white">Failed</div><div class="card-body"><h1 class="display-4 fw-bold text-danger" id="failed_pay">0</h1></div></div></div>
            <div class="col-md-3"><div class="card text-center border-warning shadow-sm"><div class="card-header bg-warning text-dark">Notify</div><div class="card-body"><h1 class="display-4 fw-bold text-warning" id="notifications">0</h1></div></div></div>
        </div>

        <div class="card shadow">
            <div class="card-header fw-bold">Simulator</div>
            <div class="card-body text-center">
                <button class="btn btn-outline-primary btn-lg m-2" onclick="send('order_created')">New Order</button>
                <button class="btn btn-outline-success btn-lg m-2" onclick="send('payment_succeeded')">Pay Success</button>
                <button class="btn btn-outline-danger btn-lg m-2" onclick="send('payment_failed')">Pay Fail</button>
                <button class="btn btn-outline-warning btn-lg m-2" onclick="send('notification_sent')">Notify</button>
            </div>
        </div>
    </div>

    <script>
        // Используем относительные пути './data' и './event'
        async function update() {
            try {
                let res = await fetch('./data');
                if (!res.ok) return;
                let data = await res.json();
                document.getElementById('total_orders').innerText = data.total_orders;
                document.getElementById('success_pay').innerText = data.success_pay;
                document.getElementById('failed_pay').innerText = data.failed_pay;
                document.getElementById('notifications').innerText = data.notifications;
            } catch(e) { console.error(e); }
        }

        async function send(type) {
            await fetch('./event', { 
                method: 'POST', 
                body: JSON.stringify({type}), 
                headers: {'Content-Type': 'application/json'} 
            });
            update();
        }

        setInterval(update, 2000);
        update(); 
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
	if port == "" { port = "3006" }

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, dashboardHTML)
	})

	
	r.GET("/data", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, metrics)
	})

	
	r.POST("/event", func(c *gin.Context) {
		var input struct { Type string `json:"type"` }
		if err := c.BindJSON(&input); err != nil { return }
		mu.Lock()
		switch input.Type {
		case "order_created": metrics.TotalOrders++
		case "payment_succeeded": metrics.SuccessPay++
		case "payment_failed": metrics.FailedPay++
		case "notification_sent": metrics.Notifications++
		}
		mu.Unlock()
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	fmt.Printf("Analytics Service running on :%s\n", port)
	r.Run(":" + port)
}
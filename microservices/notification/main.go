package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Notification struct {
	OrderID int    `json:"order_id"`
	Status  string `json:"status"`
	Time    string `json:"time"`
}

var (
	history []Notification
	mu      sync.Mutex
)

const notificationHTML = `
<!DOCTYPE html>
<html lang="ru" data-bs-theme="dark">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Notification Center</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.10.0/font/bootstrap-icons.css">
    <style>
        body { background-color: #0d1117; color: #c0caf5; min-height: 100vh; padding-top: 50px; }
        .log-container { max-width: 600px; margin: 0 auto; }
        .notif-card { border-left: 5px solid #7aa2f7; margin-bottom: 10px; transition: all 0.3s ease; }
        .status-success { border-left-color: #9ece6a; }
        .status-failed { border-left-color: #f7768e; }
        .timestamp { font-size: 0.8rem; opacity: 0.6; }
    </style>
</head>
<body>

    <div class="container log-container">
        <div class="d-flex justify-content-between align-items-center mb-4">
            <h4><i class="bi bi-bell-fill text-warning"></i> Notifications Log</h4>
            <span class="badge bg-secondary" id="count">999+ total</span>
        </div>

        <div id="notifList">
            <div class="text-center text-muted mt-5" id="emptyMsg">
                <i class="bi bi-inbox" style="font-size: 3rem;"></i>
                <p>Waiting for notifications...</p>
            </div>
        </div>
    </div>

    <script>
        async function fetchHistory() {
            try {
                const res = await fetch('/history');
                const data = await res.json();
                
                const list = document.getElementById('notifList');
                const countBadge = document.getElementById('count');
                
                if (data.length > 0) {
                    document.getElementById('emptyMsg').classList.add('d-none');
                    countBadge.innerText = data.length + ' total';
                }

                list.innerHTML = data.reverse().map(n => {
                    let borderClass = '';
                    let icon = 'bi-info-circle';
                    if (n.status.includes('success') || n.status.includes('paid')) {
                        borderClass = 'status-success';
                        icon = 'bi-check-circle-fill';
                    } else if (n.status.includes('fail') || n.status.includes('error')) {
                        borderClass = 'status-failed';
                        icon = 'bi-exclamation-triangle-fill';
                    }

                   
                    return '<div class="card bg-dark notif-card ' + borderClass + ' shadow-sm">' +
                                '<div class="card-body py-2">' +
                                    '<div class="d-flex justify-content-between align-items-center">' +
                                        '<span>' +
                                            '<i class="bi ' + icon + ' me-2"></i>' +
                                            '<strong>Order #' + n.order_id + '</strong> is <span class="badge bg-opacity-10 text-uppercase">' + n.status + '</span>' +
                                        '</span>' +
                                        '<span class="timestamp">' + n.time + '</span>' +
                                    '</div>' +
                                '</div>' +
                            '</div>';
                }).join('');
            } catch (e) { console.error(e); }
        }

        setInterval(fetchHistory, 1000);
        fetchHistory();
    </script>
</body>
</html>
`

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3005"
	}
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, notificationHTML)
	})

	r.GET("/history", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, history)
	})

	r.POST("/notify", func(c *gin.Context) {
		var n Notification
		if err := c.BindJSON(&n); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}


		currentTime := time.Now().Format("15:04:05")

		mu.Lock()
		history = append(history, Notification{
			OrderID: n.OrderID,
			Status:  n.Status,
			Time:    currentTime,
		})
		mu.Unlock()

		fmt.Printf("Notification: order %d is %s\n", n.OrderID, n.Status)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	fmt.Printf("Notification service running on port %s\n", port)
	r.Run(":" + port)
}

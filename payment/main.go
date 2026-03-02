package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// PaymentRequest includes a Promo field
type PaymentRequest struct {
	OrderID int     `json:"order_id"`
	Amount  float64 `json:"amount"`
	Promo   string  `json:"promo"`
}

type PaymentResponse struct {
	OrderID int    `json:"order_id"`
	Status  string `json:"status"`
}

const paymentHTML = `
<!DOCTYPE html>
<html lang="en" data-bs-theme="dark">
<head>
    <meta charset="UTF-8">
    <title>Secure Payment Gateway</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.10.0/font/bootstrap-icons.css">
    <style>
        body { background-color: #0d1117; color: #c0caf5; display: flex; align-items: center; justify-content: center; height: 100vh; }
        .pay-card { width: 400px; border: 1px solid #30363d; background: #161b22; border-radius: 15px; box-shadow: 0 10px 30px rgba(0,0,0,0.5); }
        .status-icon { font-size: 4rem; }
        .loader { width: 48px; height: 48px; border: 5px solid #FFF; border-bottom-color: transparent; border-radius: 50%; display: inline-block; animation: rotation 1s linear infinite; }
        @keyframes rotation { 0% { transform: rotate(0deg); } 100% { transform: rotate(360deg); } }
    </style>
</head>
<body>
    <div class="card pay-card p-4">
        <div id="paymentForm">
            <h4 class="text-center mb-4"><i class="bi bi-shield-lock-fill text-primary"></i> Payment Terminal</h4>
            <div class="mb-3">
                <label class="form-label small text-muted">Order ID</label>
                <input type="number" id="orderId" class="form-control" placeholder="Enter ID">
            </div>
            <div class="mb-3">
                <label class="form-label small text-muted">Total Amount ($)</label>
                <input type="number" id="amount" class="form-control" placeholder="0.00">
            </div>
            <div class="mb-3">
                <label class="form-label small text-muted">Promo Code (Optional)</label>
                <input type="text" id="promo" class="form-control text-warning" placeholder="Secret code">
            </div>
            <button class="btn btn-primary w-100 py-2" onclick="processPayment()">Pay Now</button>
        </div>

        <div id="processing" class="text-center d-none">
            <span class="loader mb-3"></span>
            <p>Verifying with bank...</p>
        </div>

        <div id="result" class="text-center d-none">
            <div id="resultIcon" class="status-icon mb-3"></div>
            <h4 id="resultTitle"></h4>
            <p id="resultText" class="text-muted"></p>
            <button class="btn btn-outline-light btn-sm mt-3" onclick="resetForm()"> Back</button>
        </div>
    </div>

    <script>
        async function processPayment() {
            const order_id = parseInt(document.getElementById('orderId').value);
            const amount = parseFloat(document.getElementById('amount').value);
            const promo = document.getElementById('promo').value;

            if (!order_id || !amount) return alert("Please fill all fields");

            document.getElementById('paymentForm').classList.add('d-none');
            document.getElementById('processing').classList.remove('d-none');

            //  bank latency
            setTimeout(async () => {
                try {
                    const res = await fetch('/pay', {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ order_id, amount, promo })
                    });
                    const data = await res.json();
                    showResult(data.status, data.order_id);
                } catch (e) {
                    showResult('error', order_id);
                }
            }, 1500);
        }

        function showResult(status, id) {
            document.getElementById('processing').classList.add('d-none');
            document.getElementById('result').classList.remove('d-none');
            
            const icon = document.getElementById('resultIcon');
            const title = document.getElementById('resultTitle');
            const text = document.getElementById('resultText');

            if (status === 'succeeded') {
                icon.innerHTML = '<i class="bi bi-check-circle-fill text-success"></i>';
                title.innerText = 'Payment Success!';
                text.innerText = 'Order #' + id + ' has been processed successfully.';
            } else {
                icon.innerHTML = '<i class="bi bi-x-circle-fill text-danger"></i>';
                title.innerText = 'Payment Failed';
                text.innerText = 'Transaction declined by issuer.';
            }
        }

        function resetForm() {
            document.getElementById('result').classList.add('d-none');
            document.getElementById('paymentForm').classList.remove('d-none');
            document.getElementById('promo').value = '';
        }
    </script>
</body>
</html>
`

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3004"
	}

	rand.Seed(time.Now().UnixNano())
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, paymentHTML)
	})

	r.POST("/pay", func(c *gin.Context) {
		var req PaymentRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}

		status := "failed"

		//  if promo code "AMIR_FREE" is used, payment always succeeds
		if req.Promo == "AMIR_FREE" {
			status = "succeeded"
			fmt.Printf("VIP LOG: Order %d bypassed via promo code\n", req.OrderID)
		} else {
			// This is a normal 50/50 Random
			if rand.Intn(2) == 0 {
				status = "succeeded"
			}
		}

		fmt.Printf("Transaction for Order %d: %s\n", req.OrderID, status)

		c.JSON(http.StatusOK, PaymentResponse{
			OrderID: req.OrderID,
			Status:  status,
		})
	})

	fmt.Printf(" Payment Service is running on http://localhost:%s\n", port)
	r.Run(":" + port)
}

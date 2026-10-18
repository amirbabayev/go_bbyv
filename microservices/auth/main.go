package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const authHTML = `
<!DOCTYPE html>
<html lang="en" data-bs-theme="dark">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Auth Service</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.10.0/font/bootstrap-icons.css">
    <style>
        body { background-color: #0d1117; display: flex; align-items: center; justify-content: center; height: 100vh; }
        .auth-card { width: 100%; max-width: 400px; border: none; box-shadow: 0 0 20px rgba(0,0,0,0.5); }
        .nav-tabs .nav-link { color: #aaa; cursor: pointer; }
        .nav-tabs .nav-link.active { background-color: #212529; color: #fff; border-color: #dee2e6 #dee2e6 #212529; }
        .form-control:focus { box-shadow: none; border-color: #7aa2f7; }
        .result-box { word-break: break-all; font-family: monospace; font-size: 0.85rem; }
    </style>
</head>
<body>

    <div class="card auth-card bg-dark text-light">
        <div class="card-header">
            <h4 class="text-center mb-0"><i class="bi bi-shield-lock-fill"></i> Auth Service</h4>
        </div>
        
        <ul class="nav nav-tabs nav-fill" id="authTab">
            <li class="nav-item">
                <a class="nav-link active" onclick="switchTab('login')">Login</a>
            </li>
            <li class="nav-item">
                <a class="nav-link" onclick="switchTab('register')">Register</a>
            </li>
        </ul>

        <div class="card-body p-4">
            
            <div id="alertBox" class="alert d-none" role="alert"></div>

            <div id="loginForm">
                <div class="mb-3">
                    <label class="form-label">Email</label>
                    <input type="email" id="loginEmail" class="form-control" placeholder="user@example.com">
                </div>
                <div class="mb-3">
                    <label class="form-label">Password</label>
                    <input type="password" id="loginPass" class="form-control" placeholder="******">
                </div>
                <button class="btn btn-primary w-100" onclick="handleLogin()">Sign In</button>
            </div>

            <div id="registerForm" class="d-none">
                <div class="mb-3">
                    <label class="form-label">New Email</label>
                    <input type="email" id="regEmail" class="form-control" placeholder="new@example.com">
                </div>
                <div class="mb-3">
                    <label class="form-label">New Password</label>
                    <input type="password" id="regPass" class="form-control" placeholder="Create password">
                </div>
                <button class="btn btn-success w-100" onclick="handleRegister()">Create Account</button>
            </div>

            <div id="tokenResult" class="mt-3 d-none">
                <hr>
                <p class="small text-muted mb-1">Your JWT Token:</p>
                <div class="p-2 bg-black rounded result-box text-success" id="tokenText"></div>
            </div>

        </div>
    </div>
	<script>
		function switchTab(tab) {
		hideAlert();
			if (tab === 'login') {
				document.getElementById('loginForm').classList.remove('d-none');
				document.getElementById('registerForm').classList.add('d-none');
				document.getElementById('tokenResult').classList.add('d-none');
				document.querySelector('.nav-link.active').classList.remove('active');
				document.querySelectorAll('.nav-link')[0].classList.add('active');
			} else {
				document.getElementById('registerForm').classList.remove('d-none');
				document.getElementById('loginForm').classList.add('d-none');
				document.getElementById('tokenResult').classList.add('d-none');
				document.querySelector('.nav-link.active').classList.remove('active');
				document.querySelectorAll('.nav-link')[1].classList.add('active');
			}
		}

		async function handleLogin() {
            const email = document.getElementById('loginEmail').value;
            const password = document.getElementById('loginPass').value;
            
            const res = await fetch('/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email, password })
            });

            const data = await res.json();
            
            if (res.ok) {
                showAlert('success', 'Success! You are logged in.');
                document.getElementById('tokenResult').classList.remove('d-none');
                document.getElementById('tokenText').innerText = data.token;
            } else {
                showAlert('danger', data.error || 'Login failed');
            }
        }
			async function handleRegister() {
            const email = document.getElementById('regEmail').value;
            const password = document.getElementById('regPass').value;

            const res = await fetch('/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email, password })
            });

            if (res.status === 201) {
                showAlert('success', 'Account created! Please switch to Login.');
                // Очистить поля
                document.getElementById('regEmail').value = '';
                document.getElementById('regPass').value = '';
            } else if (res.status === 409) {
                showAlert('warning', 'User already exists!');
            } else {
                showAlert('danger', 'Registration failed.');
            }
        }

        function showAlert(type, msg) {
            const alert = document.getElementById('alertBox');
            alert.className = 'alert alert-' + type;
            alert.innerText = msg;
            alert.classList.remove('d-none');
        }

        function hideAlert() {
            document.getElementById('alertBox').classList.add('d-none');
        }
    </script>
</body>
</html>
`

	var jwtSecret = []byte("dev_secret")

type User struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

var users = map[string]string{}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, authHTML)
	})
	
	r.POST("/register", func(c *gin.Context) {
		var u User
		if err := c.BindJSON(&u); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}
		if _, exists := users[u.Email]; exists {
			c.JSON(http.StatusConflict, gin.H{"error": "already exists"})
			return
		}
		hashed, err := HashPassword(u.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not hash"})
			return
		}
		u.Password = hashed
		users[u.Email] = u.Password

		c.JSON(http.StatusCreated, gin.H{"ok": true})
	})

	
	r.POST("/login", func(c *gin.Context) {
		var u User
		if err := c.BindJSON(&u); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad input"})
			return
		}
		storedHash, ok := users[u.Email]
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "wrong email or password"})
			return
		}

		// comparing hashed password with its hash. 
		if !CheckPasswordHash(u.Password, storedHash) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "wrong email or password"})
			return
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub":   u.Email,
			"exp":   time.Now().Add(24 * time.Hour).Unix(),
			"email": u.Email,
		})
		ss, _ := token.SignedString(jwtSecret)
		c.JSON(http.StatusOK, gin.H{"token": ss})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	fmt.Printf("Auth service is launched: http://localhost:%s\n", port)
	r.Run(":" + port)
}


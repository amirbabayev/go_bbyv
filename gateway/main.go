package main

import (
    "net/http"
    "net/http/httputil"
    "net/url"

    "github.com/gin-gonic/gin"
)

var services = map[string]string{
	"auth":          "http://auth:3001",
	"analytics":     "http://analytics:3006",
	"product":       "http://product:3002",
	"orders":        "http://orders:3003",
	"payment":       "http://payment:3004",
	"notifications": "http://notifications:3005",
}

const gatewayHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>AI Gateway Gold Edition</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.10.0/font/bootstrap-icons.css">
    <style>
        :root { --gold: #f1c40f; --bg: #0a0a0a; --card-bg: #141414; }
        body { background-color: var(--bg); color: #e0e0e0; display: flex; align-items: center; justify-content: center; min-height: 100vh; font-family: 'Segoe UI', sans-serif; margin: 0; }
        .gateway-card { width: 480px; background: var(--card-bg); border: 1px solid #2d2d2d; border-radius: 20px; box-shadow: 0 25px 50px rgba(0,0,0,0.9); overflow: hidden; }
        .gold-header { background: rgba(255,255,255,0.03); padding: 40px 20px; border-bottom: 1px solid #2d2d2d; text-align: center; }
        .gold-text { background: linear-gradient(135deg, #f1c40f 0%, #c5a00a 100%); -webkit-background-clip: text; -webkit-text-fill-color: transparent; font-weight: 800; letter-spacing: 1px; }
        .list-group-item { background: transparent; color: #aaa; border: none; border-bottom: 1px solid #1f1f1f; padding: 15px 30px; transition: 0.3s; display: flex; align-items: center; text-decoration: none; }
        .list-group-item:hover { background: rgba(241, 196, 15, 0.07); color: var(--gold); padding-left: 35px; }
        .service-icon { font-size: 1.2rem; margin-right: 15px; color: var(--gold); }
        .btn-gold { background: linear-gradient(135deg, #f1c40f 0%, #c5a00a 100%); color: #000; font-weight: bold; border: none; border-radius: 12px; padding: 15px; transition: 0.3s; text-decoration: none; display: block; text-align: center; }
        .btn-gold:hover { transform: translateY(-2px); box-shadow: 0 5px 15px rgba(241, 196, 15, 0.4); color: #000; }
    </style>
</head>
<body>
    <div class="gateway-card">
        <div class="gold-header">
            <h2 class="gold-text"><i class="bi bi-hexagon-half"></i> AI GATEWAY</h2>
            <p class="text-muted small">VILNIUS TECH • Premium Infrastructure</p>
        </div>
        <div class="list-group">
            <a href="/auth/" class="list-group-item"><i class="bi bi-shield-lock service-icon"></i> Security Hub</a>
            <a href="/product/" class="list-group-item"><i class="bi bi-layers service-icon"></i> Hardware Assets</a>
            <a href="/orders/" class="list-group-item"><i class="bi bi-cart4 service-icon"></i> Order Flow</a>
            <a href="/analytics/" class="list-group-item"><i class="bi bi-graph-up service-icon"></i> Core Analytics</a>
            <a href="/notifications/" class="list-group-item"><i class="bi bi-bell service-icon"></i> System Logs</a>
        </div>
        <div class="p-4">
            <a href="/ask-ui" class="btn-gold"><i class="bi bi-stars"></i> OPEN AI ASSISTANT</a>
        </div>
    </div>
</body>
</html>
`

const aiHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>AI Gold Assistant</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <style>
        body { background-color: #0a0a0a; color: #fff; font-family: 'Inter', sans-serif; }
        .chat-wrap { max-width: 600px; margin: 60px auto; background: #111; border: 1px solid #2d2d2d; border-radius: 24px; overflow: hidden; box-shadow: 0 30px 60px rgba(0,0,0,0.8); }
        .chat-header { background: #181818; padding: 20px; border-bottom: 1px solid #2d2d2d; text-align: center; color: #f1c40f; font-weight: bold; }
        .chat-area { height: 400px; overflow-y: auto; padding: 25px; display: flex; flex-direction: column; gap: 15px; }
        .msg-ai { background: #1a1a1a; padding: 12px 18px; border-radius: 15px 15px 15px 0; border-left: 3px solid #f1c40f; align-self: flex-start; max-width: 85%; }
        .msg-user { background: rgba(241, 196, 15, 0.1); color: #f1c40f; padding: 12px 18px; border-radius: 15px 15px 0 15px; align-self: flex-end; max-width: 85%; }
        .input-bar { padding: 20px; background: #181818; display: flex; gap: 10px; }
        .form-control { background: #0a0a0a; border: 1px solid #333; color: #fff; border-radius: 10px; }
        .form-control:focus { border-color: #f1c40f; background: #0a0a0a; color: #fff; box-shadow: none; }
        .btn-send { background: #f1c40f; color: #000; font-weight: bold; border-radius: 10px; border: none; padding: 0 25px; }
    </style>
</head>
<body>
    <div class="chat-wrap">
        <div class="chat-header">AI ASSISTANT PREMIUM</div>
        <div id="chat" class="chat-area">
            <div class="msg-ai">Hi there! Welcome to the future of Gemini. I am ready to assist you.</div>
        </div>
        <div class="input-bar">
            <input type="text" id="question" class="form-control" placeholder="Ask me anything...">
            <button class="btn btn-send" onclick="askAi()">Send</button>
        </div>
    </div>
    <p class="text-center"><a href="/" style="color: #444; text-decoration: none;">← Exit to Gateway</a></p>
    <script>
        async function askAi() {
            const q = document.getElementById('question').value;
            if(!q) return;
            const chat = document.getElementById('chat');
            chat.innerHTML += "<div class='msg-user'>" + q + "</div>";
            document.getElementById('question').value = "";
            const res = await fetch('/ask', {
                method: 'POST',
                body: JSON.stringify({question: q}),
                headers: {'Content-Type': 'application/json'}
            });
            const data = await res.json();
            chat.innerHTML += "<div class='msg-ai'>" + data.answer + "</div>";
            chat.scrollTop = chat.scrollHeight;
        }
    </script>
</body>
</html>
`

func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, gatewayHTML)
	})
	r.GET("/ask-ui", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, aiHTML)
	})
	r.POST("/ask", func(c *gin.Context) {
		var input struct{ Question string `json:"question"` }
		if err := c.BindJSON(&input); err != nil { return }
		c.JSON(200, gin.H{"answer": "Microservice stack is operating! respond to: " + input.Question})
	})

	for path, target := range services {
		targetURL, _ := url.Parse(target)
		proxy := httputil.NewSingleHostReverseProxy(targetURL)
		originalDirector := proxy.Director
		proxy.Director = func(req *http.Request) {
			originalDirector(req)
			req.Host = targetURL.Host
			req.URL.Host = targetURL.Host
			req.URL.Scheme = targetURL.Scheme
		}
		p := path
		r.Any("/"+p+"/*any", func(c *gin.Context) {
			c.Request.URL.Path = c.Param("any")
			proxy.ServeHTTP(c.Writer, c.Request)
		})
	}
	r.Run(":3009")
}
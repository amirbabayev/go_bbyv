package main

import (
	"fmt"
	"net/http"
	"sync"
)

var (
	counter int
	mutex   sync.Mutex
)

func main() {
	// 1. Главная страница (весь HTML тут)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Ramadan Deeds - Go Server</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link href="https://fonts.googleapis.com/css2?family=Amiri:wght@700&family=Montserrat:wght@300;600&display=swap" rel="stylesheet">
    <style>
        body { background-color: #0b131a; color: #f1d279; font-family: 'Montserrat', sans-serif; display: flex; align-items: center; justify-content: center; min-height: 100vh; margin: 0; }
        .main-card { text-align: center; background: rgba(255, 255, 255, 0.05); padding: 3rem; border-radius: 20px; border: 1px solid #f1d279; box-shadow: 0 10px 30px rgba(0,0,0,0.5); max-width: 500px; width: 90%; }
        h1 { font-family: 'Amiri', serif; font-size: 3rem; text-shadow: 0 0 15px rgba(241, 210, 121, 0.5); }
        .counter-display { font-size: 6rem; font-weight: 600; color: #fff; margin: 10px 0; }
        .btn-custom { background: transparent; border: 2px solid #f1d279; color: #f1d279; width: 70px; height: 70px; border-radius: 50%; font-size: 2rem; transition: 0.3s; }
        .btn-custom:hover { background: #f1d279; color: #0b131a; }
    </style>
</head>
<body>
    <div class="main-card">
        <h1>Alhamdulillah</h1>
        <div style="color: #fff; letter-spacing: 2px;">RAMADAN MUBARAK</div>
        <div class="counter-display" id="counter">0</div>
        <div class="d-flex justify-content-center gap-3">
            <button class="btn btn-custom" onclick="updateCounter('minus')">−</button>
            <button class="btn btn-custom" onclick="updateCounter('plus')">+</button>
        </div>
        <p class="mt-4" style="opacity: 0.6;">Counter of Good Deeds</p>
    </div>

    <script>
        const counterElement = document.getElementById('counter');

        async function updateCounter(action) {
            const res = await fetch('/update?action=' + action);
            const val = await res.text();
            counterElement.innerText = val;
        }

        async function load() {
            const res = await fetch('/get');
            const val = await res.text();
            counterElement.innerText = val;
        }
        load();
        // Обновляем данные каждые 2 секунды, чтобы видеть клики других
        setInterval(load, 2000);
    </script>
</body>
</html>
		`)
	})

	// 2. Логика получения данных
	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		fmt.Fprintf(w, "%d", counter)
		mutex.Unlock()
	})

	// 3. Логика изменения данных
	http.HandleFunc("/update", func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		action := r.URL.Query().Get("action")
		if action == "plus" {
			counter++
		} else if action == "minus" && counter > 0 {
			counter--
		}
		fmt.Fprintf(w, "%d", counter)
		mutex.Unlock()
	})

	fmt.Println("🚀 Сервер запущен: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

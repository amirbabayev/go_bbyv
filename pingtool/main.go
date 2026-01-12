package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type PingResult struct {
	URL      string
	Duration time.Duration
	Success  bool
}

var DB *sql.DB

func connectDB() {
	var err error
	dsn := "root:bbyvmk2007@tcp(127.0.0.1:3306)/pingdb"

	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}

	err = DB.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println(" Connected to MySQL!")
}

func saveToDB(result PingResult) error {
	query := `INSERT INTO ping_results (url, duration_ms, success, checked_at)
	          VALUES (?, ?, ?, ?)`

	_, err := DB.Exec(query,
		result.URL,
		result.Duration.Milliseconds(),
		result.Success,
		time.Now(),
	)

	return err
}

func pingSite(url string, result *[]PingResult, mutex *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()

	start := time.Now()
	resp, err := http.Get(url)
	duration := time.Since(start)

	isisSuccess := err == nil && resp.StatusCode == 200

	mutex.Lock()
	*result = append(*result, PingResult{
		URL:      url,
		Duration: duration,
		Success:  isisSuccess,
	})
	mutex.Unlock()

	if resp != nil {
		resp.Body.Close()
	}
}

func main() {
	connectDB()
	defer DB.Close()

	sites := []string{
		"https://google.com",
		"https://github.com",
		"https://amazon.com",
		"https://instagram.com",
		"https://youtube.com",
	}
	var results []PingResult
	var mutex sync.Mutex
	var wg sync.WaitGroup

	wg.Add(len(sites))

	for _, site := range sites {
		go pingSite(site, &results, &mutex, &wg)
	}

	wg.Wait()

	fmt.Println("\n Saving results to MySQL...")

	for _, r := range results {
		err := saveToDB(r)
		if err != nil {
			fmt.Println(" Error saving:", err)
		} else {
			fmt.Printf(" Saved: %s — %v\n", r.URL, r.Duration)
		}
	}

	fmt.Println("\n All done!")
}

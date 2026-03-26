package main

import (
	"fmt"
	"os"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Result struct {
    URL      string       
    Status   int           
    Latency  time.Duration
    Error    error      
}

func (r Result) Print() {
    if r.Error != nil {
        fmt.Printf("[ERROR] %s - %s\n", r.URL, r.Error)
    } else {
        fmt.Printf("[%d] %s - %v\n", r.Status, r.URL, r.Latency)
    }
}

func (r Result) IsSuccess() bool {
    return r.Error == nil && r.Status >= 200 && r.Status < 300
}

func fixURL(url string) string {
    if !strings.HasPrefix(url, "http") {
        return "http://" + url
    }
    return url
}

func checkURL(targetURL string, wg *sync.WaitGroup, ch chan<- Result) {
	defer wg.Done()
	targetURL = fixURL(targetURL)

	start := time.Now()
	result, err := http.Get(targetURL)
	duration := time.Since(start)

	if err != nil {
        ch <- Result{
            URL:     targetURL,
            Latency: duration,
            Error:   err,
        }
        return 
    }

	defer result.Body.Close()

	res := Result{
		URL:     targetURL,
		Status:  result.StatusCode,
		Latency: duration,
		Error:   err,
	}
	ch <- res
}

func main() {
	start := time.Now()
	if len(os.Args) < 2 {
		fmt.Println("Ошибка. Введите URL. Пример: go run main.go https://example.com")
		return
	}

	urls := os.Args[1:]

	var wg sync.WaitGroup
	results := make(chan Result)
    
	for _, url := range urls {
		wg.Add(1)

		go checkURL(url, &wg, results)
    }
	
	go func() {
		wg.Wait()
		close(results)
	}()
	var total, success int
	
	for res := range results {
		total++
		if res.IsSuccess() {
        	success++
    	}
		res.Print()
	}
	duration := time.Since(start)
	fmt.Printf("\nПроверено: %d, Успешно: %d, Время выполнения: %s\n", total, success, duration)
}

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sync"
)

type student struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func main() {
	var students []student
	mu := &sync.Mutex{}
	wg := &sync.WaitGroup{}

	for i := range math.MaxInt64 {
		url := fmt.Sprint("http://localhost:8080/api/students/", i)
		wg.Add(1)
		go func(url string, mu *sync.Mutex, wg *sync.WaitGroup) {
			fmt.Println("api call")
			defer wg.Done()
			res, err := http.Get(url)
			if err != nil {
				panic(err)
			}
			defer res.Body.Close()
			var std *student
			bytes, _ := io.ReadAll(res.Body)
			json.Unmarshal(bytes, &std)
			mu.Lock()
			students = append(students, *std)
			mu.Unlock()
		}(url, mu, wg)
	}

	wg.Wait()
	for _, val := range students {
		fmt.Println(val)
	}
}

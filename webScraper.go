package main

import (
	"fmt"
	"net/http"
)

func FetchURL(url string, ch chan string) {
	resp, err := http.Get(url)
	if err != nil {
		ch <- fmt.Sprintf("Error fetching %s:%v", url, err)
		return
	}
	ch <- fmt.Sprintf("Fetched %s - Status %s", url, resp.Status)
}

func main() {

	urls := []string{
		"https://golang.org",
		"https://example.com",
		"https://github.com",
	}

	ch := make(chan string)

	for _, url := range urls {
		go FetchURL(url, ch)
	}

	for range urls {
		fmt.Println(<-ch)
	}
}

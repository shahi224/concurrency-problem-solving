package main

import (
	"fmt"
	"sync"
)

var counter int
var mu sync.Mutex

func Increment(wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 3; i++ {
		mu.Lock()
		counter++
		fmt.Println("Couunter:", counter)
		mu.Unlock()
	}
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go Increment(&wg)
	}
	wg.Wait()
	fmt.Println("Final counter:", counter)
}

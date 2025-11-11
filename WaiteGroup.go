package main

import (
	"fmt"
	"sync"
	"time"
)

func Staf(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 3; i++ {
		fmt.Printf("Staf %d: task %d done\n", id, i)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go Staf(i, &wg)
	}
	wg.Wait()
	fmt.Println("All stafs complete their tasks")
}

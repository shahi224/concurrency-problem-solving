package main

import (
	"fmt"
	"time"
)

func Worker1(ch chan string) {
	for i := 1; i <= 3; i++ {
		ch <- fmt.Sprintf("Worker 1 : Task %d done", i)
		time.Sleep(400 * time.Millisecond)
	}
}

func Worker2(ch chan string) {
	for i := 1; i <= 3; i++ {
		ch <- fmt.Sprintf("Worker 2: Task %d done", i)
		time.Sleep(400 * time.Millisecond)
	}
}

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go Worker1(ch1)
	go Worker2(ch2)

	for i := 0; i < 6; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}
	fmt.Println("All work done")
}

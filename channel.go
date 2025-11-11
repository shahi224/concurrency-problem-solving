// package main

// import (
// 	"fmt"
// 	"time"
// )

// func Worker(name string, ch chan string) {
// 	for i := 1; i <= 3; i++ {
// 		msg := fmt.Sprintf("%s: work, %d done", name, i)
// 		ch <- msg
// 		time.Sleep(500 * time.Millisecond)
// 	}
// }

// func main() {
// 	ch := make(chan string)

// 	go Worker("Worker 1", ch)
// 	go Worker("Worker 2", ch)

// 	for i := 1; i <= 6; i++ {
// 		fmt.Println(<-ch)
// 	}
// }

// Advanced version

package main

import (
	"fmt"
	"time"
)

func Worker(ch chan string) {
	for i := 1; i <= 3; i++ {
		ch <- fmt.Sprintf("Task %d complete", i)
		time.Sleep(500 * time.Millisecond)
	}
	close(ch)
}

func main() {
	ch := make(chan string)

	go Worker(ch)

	for msg := range ch {
		fmt.Println(msg)
	}

	fmt.Println("All task done")
}

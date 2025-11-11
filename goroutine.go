// with goroutine

// package main

// import (
// 	"fmt"
// 	"time"
// )

// func Task(name string) {
// 	for i := 1; i <= 5; i++ {
// 		fmt.Println(name, ":", i)
// 		time.Sleep(500 * time.Millisecond)
// 	}
// }

// func main() {
// 	start := time.Now()

// 	go Task("Task 1")
// 	go Task("Task 2")
// 	go Task("Task 3")

// 	time.Sleep(4 * time.Second)

// 	duration := time.Since(start)
// 	fmt.Println("Total time taken:", duration)
// }

// without goroutine

package main

import (
	"fmt"
	"time"
)

func Task(name string) {
	for i := 1; i <= 5; i++ {
		fmt.Println(name, ":", i)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	start := time.Now()

	Task("Task 1")
	Task("Task 2")
	Task("Task 3")

	duration := time.Since(start)
	fmt.Println("Total time taken:", duration)
}

// sum of digits

// package main

// import "fmt"

// func main() {
// 	var num int
// 	fmt.Println("Enetr a number:")
// 	fmt.Scan(&num)

// 	sum := 0

// 	for num != 0 {
// 		digit := num % 10
// 		sum += digit
// 		num /= 10

// 	}

// 	fmt.Println("Sum of digits:", sum)
// }

// check is palindrome

// package main

// import "fmt"

// func main() {
// 	var num int
// 	fmt.Println("Enter a number:")
// 	fmt.Scan(&num)

// 	reversed := 0
// 	originel := num
// 	for num != 0 {
// 		digit := num % 10
// 		reversed = reversed*10 + digit
// 		num = num / 10
// 	}
// 	if originel == reversed {
// 		fmt.Println("number is palindrome")
// 	} else {
// 		fmt.Println("number is not palindrome")
// 	}
// }

// reverse an array

package main

import "fmt"

func main() {
	arr := []int{10, 20, 30, 40, 50}
	fmt.Println("Original array:", arr)

	for i, j := 0, len(arr)-1; i < j; i, j = i+1, j-1 {
		arr[i], arr[j] = arr[j], arr[i]
	}

	fmt.Println("Reversed array:", arr)
}

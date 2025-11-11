// bubble sort

// package main

// import "fmt"

// func main() {
// 	arr := []int{5, 3, 6, 4, 2, 1}
// 	n := len(arr)

// 	for i := 0; i < n-1; i++ {
// 		for j := 0; j < n-i-1; j++ {
// 			if arr[j] > arr[j+1] {
// 				arr[j], arr[j+1] = arr[j+1], arr[j]
// 			}
// 		}
// 	}

// 	fmt.Println("Sorted array(Bubble sort):", arr)
// }

// insertion sort

// package main

// import "fmt"

// func main() {
// 	arr := []int{9, 3, 5, 1, 7}

// 	for i := 1; i < len(arr); i++ {
// 		key := arr[i]
// 		j := i - 1

// 		for j >= 0 && arr[j] > key {
// 			arr[j+1] = arr[j]
// 			j--
// 		}
// 		arr[j+1] = key
// 	}

// 	fmt.Println("Sorted array(Insertion sort):", arr)
// }

// merge sort

package main

import "fmt"

func Merge(right, left []int) []int {
	result := []int{}
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

func mergeSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	mid := len(arr) / 2
	left := mergeSort(arr[:mid])
	right := mergeSort(arr[mid:])
	return Merge(left, right)
}

func main() {
	arr := []int{8, 3, 7, 4, 2, 9, 5}
	sorted := mergeSort(arr)
	fmt.Println("Sorted array (Merge Sort):", sorted)
}

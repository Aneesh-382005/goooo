package main

import "fmt"

func main() {
	var intSlice = []int{1, 2, 3}
	fmt.Println(sumsSlice(intSlice))

	var floatSlice = []float32{1.1, 2.2, 3.3}
	fmt.Println(sumsSlice(floatSlice))

	var emptySlice = []int{}
	fmt.Println(isEmpty(intSlice))
	fmt.Println(isEmpty(emptySlice))
}

func sumsSlice[T int | float32 | float64] (slice []T) T {
	var sum T
	for _, v := range slice {
		sum += v
	}
	return sum
} 

func isEmpty[T any] (slice[] T) bool {
	return len(slice) == 0
}

package main

import "fmt"

func main() {
	fmt.Println("=== Solution 3: Slices ===\n")

	// Create a slice of integers
	nums := []int{1, 2, 3, 4, 5}
	fmt.Printf("Original slice: %v\n", nums)

	// Print length and capacity
	fmt.Printf("Length: %d, Capacity: %d\n", len(nums), cap(nums))

	// Append numbers
	nums = append(nums, 6, 7, 8)
	fmt.Printf("After append: %v\n", nums)
	fmt.Printf("New Length: %d, Capacity: %d\n", len(nums), cap(nums))

	// Create subset slice
	subset := nums[2:5]
	fmt.Printf("Subset [2:5]: %v\n", subset)

	// Create slice using make
	s := make([]int, 5, 10)
	fmt.Printf("make([]int, 5, 10): %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	// Test remove function
	testNums := []int{1, 2, 3, 4, 5}
	fmt.Printf("\nOriginal: %v\n", testNums)
	testNums = remove(testNums, 2)
	fmt.Printf("After removing index 2: %v\n", testNums)

	// Test reverse function
	testReverse := []int{1, 2, 3, 4, 5}
	fmt.Printf("\nOriginal: %v\n", testReverse)
	reverse(testReverse)
	fmt.Printf("After reverse: %v\n", testReverse)

	// Test max function
	testMax := []int{3, 7, 2, 9, 1, 5}
	fmt.Printf("\nSlice: %v\n", testMax)
	fmt.Printf("Maximum: %d\n", max(testMax))

	// Test removeDuplicates function
	testDupes := []int{1, 2, 2, 3, 4, 3, 5, 1}
	fmt.Printf("\nWith duplicates: %v\n", testDupes)
	result := removeDuplicates(testDupes)
	fmt.Printf("After removing duplicates: %v\n", result)
}

func remove(slice []int, index int) []int {
	// Combine slice before index with slice after index
	return append(slice[:index], slice[index+1:]...)
}

func reverse(slice []int) {
	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]
	}
}

func max(slice []int) int {
	if len(slice) == 0 {
		return 0
	}

	maximum := slice[0]
	for _, value := range slice {
		if value > maximum {
			maximum = value
		}
	}
	return maximum
}

func removeDuplicates(slice []int) []int {
	seen := make(map[int]bool)
	result := []int{}

	for _, value := range slice {
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}

	return result
}

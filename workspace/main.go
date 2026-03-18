package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("=== Day 1: Go Fundamentals Examples ===\n")

	// Variables and Types
	variablesExample()
	constantsExample()
	controlFlowExample()
	slicesExample()
	pointersExample()
}

func variablesExample() {
	fmt.Println("--- Variables and Types ---")

	// Different ways to declare variables
	var name string = "Gopher"
	var age = 10
	count := 42

	fmt.Printf("Name: %s, Age: %d, Count: %d\n", name, age, count)

	// Zero values
	var number int
	var text string
	var ready bool
	fmt.Printf("Zero values - int: %d, string: '%s', bool: %t\n", number, text, ready)

	// Type conversions
	var i int = 42
	var f float64 = float64(i)
	fmt.Printf("Int: %d, Float: %.2f\n", i, f)

	// String conversions
	numStr := "123"
	num, _ := strconv.Atoi(numStr)
	fmt.Printf("String '%s' to int: %d\n\n", numStr, num)
}

func constantsExample() {
	fmt.Println("--- Constants ---")

	const Pi = 3.14159
	const Greeting = "Hello"

	fmt.Printf("Pi: %.5f\n", Pi)
	fmt.Printf("Greeting: %s\n", Greeting)

	// iota enumeration
	const (
		Sunday = iota
		Monday
		Tuesday
		Wednesday
	)
	fmt.Printf("Days: Sun=%d, Mon=%d, Tue=%d, Wed=%d\n\n", Sunday, Monday, Tuesday, Wednesday)
}

func controlFlowExample() {
	fmt.Println("--- Control Flow ---")

	// If statement
	x := 15
	if x > 10 {
		fmt.Printf("%d is greater than 10\n", x)
	}

	// If with short statement
	if y := x * 2; y > 20 {
		fmt.Printf("Double of %d is %d (greater than 20)\n", x, y)
	}

	// For loop
	fmt.Print("Counting: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// Range over slice
	numbers := []int{10, 20, 30, 40}
	fmt.Print("Numbers: ")
	for _, num := range numbers {
		fmt.Printf("%d ", num)
	}
	fmt.Println()

	// Switch statement
	day := "Monday"
	switch day {
	case "Monday":
		fmt.Println("Start of the work week")
	case "Friday":
		fmt.Println("Almost weekend!")
	default:
		fmt.Println("It's a regular day")
	}

	// Switch without condition
	score := 85
	switch {
	case score >= 90:
		fmt.Println("Grade: A")
	case score >= 80:
		fmt.Println("Grade: B")
	case score >= 70:
		fmt.Println("Grade: C")
	default:
		fmt.Println("Grade: F")
	}
	fmt.Println()
}

func slicesExample() {
	fmt.Println("--- Slices ---")

	// Create slice
	nums := []int{1, 2, 3, 4, 5}
	fmt.Printf("Original: %v\n", nums)

	// Slicing operations
	fmt.Printf("nums[1:4]: %v\n", nums[1:4])
	fmt.Printf("nums[:3]: %v\n", nums[:3])
	fmt.Printf("nums[2:]: %v\n", nums[2:])

	// Append
	nums = append(nums, 6, 7, 8)
	fmt.Printf("After append: %v\n", nums)

	// Length and capacity
	fmt.Printf("Length: %d, Capacity: %d\n", len(nums), cap(nums))

	// Make with capacity
	s := make([]int, 3, 5)
	fmt.Printf("make([]int, 3, 5) - len: %d, cap: %d, values: %v\n", len(s), cap(s), s)

	// Slices are references
	original := []int{1, 2, 3}
	modified := original
	modified[0] = 999
	fmt.Printf("Original after modifying copy: %v (slices share data!)\n\n", original)
}

func pointersExample() {
	fmt.Println("--- Pointers ---")

	// Basic pointer usage
	x := 42
	p := &x
	fmt.Printf("x value: %d\n", x)
	fmt.Printf("x address: %p\n", &x)
	fmt.Printf("p points to: %p\n", p)
	fmt.Printf("p dereferenced: %d\n", *p)

	// Modify through pointer
	*p = 21
	fmt.Printf("x after *p = 21: %d\n", x)

	// Pointers with functions
	value := 100
	fmt.Printf("Before increment: %d\n", value)
	incrementByPointer(&value)
	fmt.Printf("After increment: %d\n", value)

	// Nil pointer
	var ptr *int
	if ptr == nil {
		fmt.Println("ptr is nil")
	}
	fmt.Println()
}

func incrementByPointer(n *int) {
	*n = *n + 1
}

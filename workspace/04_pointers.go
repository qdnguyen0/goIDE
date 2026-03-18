package main

import "fmt"

func main() {
	fmt.Println("=== Solution 4: Pointers ===\n")

	// Declare variable and pointer
	x := 42
	p := &x

	// Print address and value
	fmt.Printf("Address of x: %p\n", &x)
	fmt.Printf("Value at p: %d\n", *p)

	// Change value using pointer
	*p = 100
	fmt.Printf("x after *p = 100: %d\n\n", x)

	// Test swap function
	a, b := 5, 10
	fmt.Printf("Before swap: a=%d, b=%d\n", a, b)
	swap(&a, &b)
	fmt.Printf("After swap: a=%d, b=%d\n\n", a, b)

	// Test double function
	value := 21
	fmt.Printf("Before double: %d\n", value)
	double(&value)
	fmt.Printf("After double: %d\n\n", value)

	// Demonstrate difference between value and pointer
	num := 42
	fmt.Printf("Original num: %d\n", num)

	modifyValue(num)
	fmt.Printf("After modifyValue (pass by value): %d\n", num)

	modifyPointer(&num)
	fmt.Printf("After modifyPointer (pass by reference): %d\n", num)

	fmt.Println("\nKey takeaway:")
	fmt.Println("- Pass by value: function gets a copy, original unchanged")
	fmt.Println("- Pass by pointer: function can modify the original")
}

func swap(a *int, b *int) {
	temp := *a
	*a = *b
	*b = temp
}

func double(n *int) {
	*n = *n * 2
}

func modifyValue(x int) {
	x = 100 // This only changes the copy
}

func modifyPointer(x *int) {
	*x = 100 // This changes the original
}

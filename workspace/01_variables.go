package main

import "fmt"

func main() {
	fmt.Println("=== Solution 1: Variables and Types ===\n")

	// Declare a variable 'name' of type string
	var name string = "Gopher"

	// Declare a variable 'age' using type inference
	age := 25

	// Declare multiple variables in one line
	x, y := 10, 20

	// Print all variables
	fmt.Printf("Name: %s, Age: %d, X: %d, Y: %d\n", name, age, x, y)

	// Float and int multiplication with conversion
	var price float64 = 19.99
	var quantity int = 3
	total := int(price * float64(quantity))

	fmt.Printf("Price: $%.2f, Quantity: %d, Total: $%d\n", price, quantity, total)

	// Constants for days of the week using iota
	const (
		Monday = iota
		Tuesday
		Wednesday
		Thursday
		Friday
		Saturday
		Sunday
	)

	fmt.Printf("\nDays of the week:\n")
	fmt.Printf("Monday: %d\n", Monday)
	fmt.Printf("Tuesday: %d\n", Tuesday)
	fmt.Printf("Wednesday: %d\n", Wednesday)
	fmt.Printf("Thursday: %d\n", Thursday)
	fmt.Printf("Friday: %d\n", Friday)
	fmt.Printf("Saturday: %d\n", Saturday)
	fmt.Printf("Sunday: %d\n", Sunday)
}

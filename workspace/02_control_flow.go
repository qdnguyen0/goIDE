package main

import "fmt"

func main() {
	fmt.Println("=== Solution 2: Control Flow ===\n")

	// Test checkNumber function
	fmt.Println("Checking numbers:")
	fmt.Printf("10 is %s\n", checkNumber(10))
	fmt.Printf("-5 is %s\n", checkNumber(-5))
	fmt.Printf("0 is %s\n", checkNumber(0))

	// Print numbers 1 to 10
	fmt.Print("\nNumbers 1-10: ")
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// Print even numbers from 0 to 20
	fmt.Print("Even numbers 0-20: ")
	for i := 0; i <= 20; i += 2 {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// Create slice of fruits
	fruits := []string{"apple", "banana", "orange", "grape", "mango"}

	// Print each fruit with index
	fmt.Println("\nFruits:")
	for index, fruit := range fruits {
		fmt.Printf("%d: %s\n", index, fruit)
	}

	// Day of the week switch
	day := 3
	fmt.Printf("\nDay %d is ", day)
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	default:
		fmt.Println("Invalid day")
	}

	// Age categorization
	age := 25
	fmt.Printf("\nAge %d: ", age)
	switch {
	case age < 13:
		fmt.Println("child")
	case age < 20:
		fmt.Println("teenager")
	case age < 60:
		fmt.Println("adult")
	default:
		fmt.Println("senior")
	}

	// FizzBuzz
	fmt.Println("\nFizzBuzz (1-30):")
	for i := 1; i <= 30; i++ {
		switch {
		case i%15 == 0:
			fmt.Printf("FizzBuzz ")
		case i%3 == 0:
			fmt.Printf("Fizz ")
		case i%5 == 0:
			fmt.Printf("Buzz ")
		default:
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println()
}

func checkNumber(n int) string {
	if n > 0 {
		return "positive"
	} else if n < 0 {
		return "negative"
	}
	return "zero"
}

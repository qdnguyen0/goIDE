package main

import "fmt"

func main() {
	fmt.Println("=== Solution 5: Grade Tracker Challenge ===\n")

	// Initial grades
	grades := []int{85, 92, 78, 90, 88, 76, 95}

	// Print initial report
	printReport(grades)

	// Add a new grade
	fmt.Println("\n--- Adding grade 88 ---")
	addGrade(&grades, 88)
	printReport(grades)

	// Try adding invalid grade
	fmt.Println("\n--- Trying to add invalid grade 105 ---")
	addGrade(&grades, 105)

	// Test sorting
	fmt.Println("\n--- Sorting grades ---")
	sortGrades(grades)
	fmt.Printf("Sorted grades: %v\n", grades)
}

func average(grades []int) float64 {
	if len(grades) == 0 {
		return 0.0
	}

	sum := 0
	for _, grade := range grades {
		sum += grade
	}

	return float64(sum) / float64(len(grades))
}

func highest(grades []int) int {
	if len(grades) == 0 {
		return 0
	}

	max := grades[0]
	for _, grade := range grades {
		if grade > max {
			max = grade
		}
	}

	return max
}

func lowest(grades []int) int {
	if len(grades) == 0 {
		return 0
	}

	min := grades[0]
	for _, grade := range grades {
		if grade < min {
			min = grade
		}
	}

	return min
}

func countPassing(grades []int) int {
	count := 0
	for _, grade := range grades {
		if grade >= 70 {
			count++
		}
	}
	return count
}

func letterGrade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}

func addGrade(grades *[]int, grade int) {
	if grade < 0 || grade > 100 {
		fmt.Printf("Invalid grade: %d (must be 0-100)\n", grade)
		return
	}

	*grades = append(*grades, grade)
	fmt.Printf("Added grade: %d\n", grade)
}

func printReport(grades []int) {
	fmt.Println("\n===== Grade Report =====")
	fmt.Printf("Total students: %d\n\n", len(grades))

	fmt.Println("Individual grades:")
	for i, grade := range grades {
		fmt.Printf("Student %d: %3d (%s)\n", i+1, grade, letterGrade(grade))
	}

	fmt.Println("\nStatistics:")
	fmt.Printf("Average: %.2f\n", average(grades))
	fmt.Printf("Highest: %d\n", highest(grades))
	fmt.Printf("Lowest: %d\n", lowest(grades))

	passing := countPassing(grades)
	passingPercentage := float64(passing) / float64(len(grades)) * 100
	fmt.Printf("Passing (>=70): %d/%d (%.1f%%)\n", passing, len(grades), passingPercentage)
	fmt.Println("========================")
}

func sortGrades(grades []int) {
	// Bubble sort implementation
	n := len(grades)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if grades[j] > grades[j+1] {
				grades[j], grades[j+1] = grades[j+1], grades[j]
			}
		}
	}
}

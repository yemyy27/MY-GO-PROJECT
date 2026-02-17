package main

import "fmt"

func main() {
	name := "Kareem"
	fmt.Println("====== Welcome to Go! ======")
	fmt.Println("Hello,", name)
	fmt.Println()

	// Math Operations
	fmt.Println("--- Math Operations ---")
	sum := add(3, 5)
	fmt.Printf("3 + 5 = %d\n", sum)

	diff := subtract(10, 3)
	fmt.Printf("10 - 3 = %d\n", diff)

	product := multiply(4, 7)
	fmt.Printf("4 × 7 = %d\n", product)

	quotient := divide(20, 4)
	fmt.Printf("20 ÷ 4 = %d\n", quotient)
	fmt.Println()

	// Arrays and Loops
	fmt.Println("--- Arrays and Loops ---")
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Print("Numbers: ")
	for _, num := range numbers {
		fmt.Printf("%d ", num)
	}
	fmt.Println()
	fmt.Println()

	// String Operations
	fmt.Println("--- String Operations ---")
	greeting := "Go is awesome!"
	fmt.Printf("Original: %s\n", greeting)
	fmt.Printf("Length: %d characters\n", len(greeting))
	fmt.Println()

	// Conditional Logic
	fmt.Println("--- Conditional Logic ---")
	age := 25
	if age >= 18 {
		fmt.Printf("%s is an adult (age: %d)\n", name, age)
	}
	fmt.Println()

	// Map Example
	fmt.Println("--- Maps (Key-Value) ---")
	skills := map[string]string{
		"Language": "Go",
		"Status":   "Learning",
		"Level":    "Beginner",
	}
	for key, value := range skills {
		fmt.Printf("%s: %s\n", key, value)
	}
	fmt.Println()

	fmt.Println("====== Program Complete! ======")
}

func add(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}

func multiply(a, b int) int {
	return a * b
}

func divide(a, b int) int {
	if b == 0 {
		fmt.Println("Error: Division by zero!")
		return 0
	}
	return a / b
}

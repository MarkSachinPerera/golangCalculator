package main

import (
	"fmt"
	"strings"
	"strconv"
)



func main() {
	
	var input string
	fmt.Print("Enter your calculation (e.g., 2 + 3): ")
	fmt.Scanln(&input)

	
	opIndex := strings.IndexAny(input, "+-*/")
	if opIndex == -1 {
		fmt.Println("Error: no valid operator found")
		return
	}

	left := strings.TrimSpace(input[:opIndex])
	opp := strings.TrimSpace(string(input[opIndex]))
	right := strings.TrimSpace(input[opIndex+1:])

	x, err1 := strconv.Atoi(left)
	y, err2 := strconv.Atoi(right)

	fmt.Println("x:", x, "y:", y, "operator:", opp)

	if err1 != nil || err2 != nil {
		fmt.Println("Error: Invalid number input")
		return
	}

	switch opp {
		case "+":
			fmt.Printf("Result: %d\n", add(x, y))
		case "-":
			fmt.Printf("Result: %d\n", subtract(x, y))
		case "*":
			fmt.Printf("Result: %d\n", multiply(x, y))
		case "/":
			result := divide(x, y)
			if result != 0 {
				fmt.Printf("Result: %d\n", result)
			}
		default:
			fmt.Println("Error: Invalid operator. Please use +, -, *, or /.")
	}

}


func add(x int, y int) int {
	return x + y
}

func subtract(x int, y int) int {
	return x-y
}

func multiply(x int, y int) int {
	return x*y
}

func divide(x int, y int) int {

	if y == 0 {
		fmt.Println("Error: Division by zero")
		return 0
	}
	return x/y
}
package main
import (
	"fmt"
	"os"
	"strconv"
	"strings"
    PS "PushSwap/PKG"
)
// Main function to read input and check if the stack is sorted
func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run main.go \"2 1 3 6 8 5\"")
		return
	}
	// Parse input arguments
	arg := os.Args[1]
	strNumbers := strings.Fields(arg)
    //TODO: modify the str (spaces)

	stack_A := make([]int, len(strNumbers))

    // FIXME (will be user later) stack_B := make([]int, len(strNumbers)) 
	for i, strNum := range strNumbers {
		num, err := strconv.Atoi(strNum)
		if err != nil {
			fmt.Println("Error: All arguments must be integers")
			return
		}
		stack_A[i] = num
	}
	// Check if the stack is sorted
	if PS.IsSorted(stack_A) && len(stack_A) != 0 {
		fmt.Println("The stack is already sorted.")
	} else if len(stack_A) == 0 {
		fmt.Println("The stack is empty.")
    } else {
		fmt.Println("The stack is not sorted.")
	}
    fmt.Println(stack_A)
    fmt.Println(len(stack_A))
}
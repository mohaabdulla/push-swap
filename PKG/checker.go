package functions

// import (
// 	"fmt"
// 	"os"
// 	"strconv"
// 	"strings"
// )

// type Stack []int

// type Memory struct {
//     a Stack
//     b Stack
// }


// // main is the entry point of the program
// func main() {
// 	// Check if there are enough command line arguments
// 	if len(os.Args) < 2 {
// 		printUsage()
// 		return
// 	}

// 	// Parse the arguments
// 	a, err := parseArguments(strings.Split(os.Args[1], " "))
// 	if err != nil {
// 		printError(err)
// 		return
// 	}

// 	// Initialize an empty stack
// 	b := &Stack{}

// 	// Read instructions from standard input
// 	instructions, err := readInstructions()
// 	if err != nil {
// 		printError(err)
// 		return
// 	}

// 	// Execute the instructions
// 	for _, instruction := range instructions {
// 		if err := executeInstruction(instruction, a, b); err != nil {
// 			printError(err)
// 			return
// 		}
// 	}

// 	// Check if the stack is sorted and empty
// 	if a.IsSorted() && len(b.elements) == 0 {
// 		fmt.Println("OK")
// 	} else {
// 		fmt.Println("KO")
// 	}
// }

// // printUsage prints the usage message
// func printUsage() {
// 	fmt.Println("Usage: pushswap <numbers>")
// }

// // printError prints an error message
// func printError(err error) {
// 	fmt.Fprintln(os.Stderr, "Error:", err)
// }

// // readInstructions reads instructions from standard input
// func readInstructions() ([]string, error) {
// 	var instructions []string
// 	for {
// 		var instruction string
// 		if _, err := fmt.Scanln(&instruction); err != nil {
// 			if err.Error() == "EOF" {
// 				break
// 			}
// 			return nil, err
// 		}
// 		instructions = append(instructions, instruction)
// 	}
// 	return instructions, nil
// }

// func parseArguments(args []string) (*Stack, error) {
// 	a := &Stack{}
// 	for _, arg := range args {
// 		value, err := strconv.Atoi(arg)
// 		if err != nil {
// 			return nil, fmt.Errorf("error: %v", err)
// 		}
// 		a.Push(value)
// 	}
// 	return a, nil
// }

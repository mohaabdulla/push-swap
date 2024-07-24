package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
    "strconv"
)

// Stack represents a stack data structure
type Stack []int

// Push adds an element to the stack
func (s *Stack) Push(value int) {
    *s = append(*s, value)
}

// Pop removes and returns the top element of the stack
func (s *Stack) Pop() int {
    if len(*s) == 0 {
        fmt.Println("Error: Stack underflow")
        return 0
    }
    value := (*s)[0]
    *s = (*s)[1:len(*s)]
    return value
}

// Swap swaps the first two elements of the stack
func (s *Stack) Swap() {
    if len(*s) < 2 {
        return
    }
    (*s)[0], (*s)[1] = (*s)[1], (*s)[0]
}

// ReverseRotate rotates the stack in reverse
func (s *Stack) ReverseRotate() {
    if len(*s) == 0 {
        return
    }
    value := (*s)[len(*s)-1]
    copy((*s)[1:], (*s)[:len(*s)-1])
    (*s)[0] = value
}

// IsSorted checks if the stack is sorted in ascending order
func (s *Stack) IsSorted() bool {
    for i := 1; i < len(*s); i++ {
        if (*s)[i-1] > (*s)[i] {
            return false
        }
    }
    return true
}

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: ./checker <initial stack>")
        return
    }

    // Initialize the stack 'a' with command line arguments
    var stackA Stack
    for _, arg := range strings.Fields(os.Args[1]) {
        value, err := strconv.Atoi(arg)
        if err != nil {
            fmt.Println("Error: Invalid number")
            return
        }
        stackA.Push(value)
    }

    var stackB Stack
    scanner := bufio.NewScanner(os.Stdin)

    // Read commands from standard input and execute them
    for scanner.Scan() {
        command := scanner.Text()
        switch command {
        case "sa":
            stackA.Swap()
			fmt.Println("stackA: ",stackA)
			fmt.Println("stackB: ",stackB)

        case "rra":
            stackA.ReverseRotate()
			fmt.Println("stackA: ",stackA)
			fmt.Println("stackB: ",stackB)

        case "pb":
            stackB.Push(stackA.Pop())
			fmt.Println("stackA: ",stackA)
			fmt.Println("stackB: ",stackB)

        case "pa":
            stackA.Push(stackB.Pop())
			fmt.Println("stackA: ",stackA)
			fmt.Println("stackB: ",stackB)
			
        default:
            fmt.Println("Error: Unknown command", command)
            return
        }
    }

    if err := scanner.Err(); err != nil {
        fmt.Println("Error:", err)
        return
    }

    if stackA.IsSorted() {
		fmt.Println(stackA)
        fmt.Println("OK")
    } else {
        fmt.Println("KO")
		fmt.Println(stackA)

    }
}

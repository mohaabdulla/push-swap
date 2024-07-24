// package main

// import (
//     "bufio"
//     "fmt"
//     "os"
//     "strings"
//     "strconv"
// )

// // Stack represents a stack data structure
// type Stack []int

// // Push adds an element to the stack
// func (s *Stack) Push(value int) {
//     *s = append(*s, value)
// }

// // Pop removes and returns the top element of the stack
// func (s *Stack) Pop() int {
//     if len(*s) == 0 {
//         fmt.Println("Error: Stack underflow")
//         return 0
//     }
//     value := (*s)[0]
//     *s = (*s)[1:len(*s)]
//     return value
// }

// // Swap swaps the first two elements of the stack
// func (s *Stack) Swap() {
//     if len(*s) < 2 {
//         return
//     }
//     (*s)[0], (*s)[1] = (*s)[1], (*s)[0]
// }

// // ReverseRotate rotates the stack in reverse
// func (s *Stack) ReverseRotate() {
//     if len(*s) == 0 {
//         return
//     }
//     value := (*s)[len(*s)-1]
//     copy((*s)[1:], (*s)[:len(*s)-1])
//     (*s)[0] = value
// }

// // IsSorted checks if the stack is sorted in ascending order
// func (s *Stack) IsSorted() bool {
//     for i := 1; i < len(*s); i++ {
//         if (*s)[i-1] > (*s)[i] {
//             return false
//         }
//     }
//     return true
// }

// func main() {
//     if len(os.Args) < 2 {
//         fmt.Println("Usage: ./checker <initial stack>")
//         return
//     }

//     // Initialize the stack 'a' with command line arguments
//     var stackA Stack
//     for _, arg := range strings.Fields(os.Args[1]) {
//         value, err := strconv.Atoi(arg)
//         if err != nil {
//             fmt.Println("Error: Invalid number")
//             return
//         }
//         stackA.Push(value)
//     }

//     var stackB Stack
//     scanner := bufio.NewScanner(os.Stdin)

//     // Read commands from standard input and execute them
//     for scanner.Scan() {
//         command := scanner.Text()
//         switch command {
//         case "sa":
//             stackA.Swap()
// 			fmt.Println("stackA: ",stackA)
// 			fmt.Println("stackB: ",stackB)

//         case "rra":
//             stackA.ReverseRotate()
// 			fmt.Println("stackA: ",stackA)
// 			fmt.Println("stackB: ",stackB)

//         case "pb":
//             stackB.Push(stackA.Pop())
// 			fmt.Println("stackA: ",stackA)
// 			fmt.Println("stackB: ",stackB)

//         case "pa":
//             stackA.Push(stackB.Pop())
// 			fmt.Println("stackA: ",stackA)
// 			fmt.Println("stackB: ",stackB)

//         default:
//             fmt.Println("Error: Unknown command", command)
//             return
//         }
//     }

//     if err := scanner.Err(); err != nil {
//         fmt.Println("Error:", err)
//         return
//     }

//     if stackA.IsSorted() {
// 		fmt.Println(stackA)
//         fmt.Println("OK")
//     } else {
//         fmt.Println("KO")
// 		fmt.Println(stackA)

//     }
// }

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Stack struct {
	elements []int
}

func (s *Stack) Push(value int) {
	s.elements = append(s.elements, value)
}

func (s *Stack) Pop() int {
	if len(s.elements) == 0 {
		return -1 // Handle underflow error
	}
	value := s.elements[len(s.elements)-1]
	s.elements = s.elements[:len(s.elements)-1]
	return value
}

func (s *Stack) Swap() {
	if len(s.elements) < 2 {
		return
	}
	s.elements[len(s.elements)-1], s.elements[len(s.elements)-2] = s.elements[len(s.elements)-2], s.elements[len(s.elements)-1]
}

func (s *Stack) Rotate() {
	if len(s.elements) == 0 {
		return
	}
	value := s.elements[len(s.elements)-1]
	copy(s.elements[1:], s.elements)
	s.elements[0] = value
}

func (s *Stack) ReverseRotate() {
	if len(s.elements) == 0 {
		return
	}
	value := s.elements[0]
	copy(s.elements[:len(s.elements)-1], s.elements[1:])
	s.elements[len(s.elements)-1] = value
}

func (s *Stack) IsSorted() bool {
	for i := 0; i < len(s.elements)-1; i++ {
		if s.elements[i] > s.elements[i+1] {
			return false
		}
	}
	return true
}

func parseArguments(args []string) (*Stack, error) {
	a := &Stack{}
	for _, arg := range args {
		value, err := strconv.Atoi(arg)
		if err != nil {
			return nil, fmt.Errorf("error: %v", err)
		}
		a.Push(value)
	}
	return a, nil
}

func executeInstruction(instruction string, a, b *Stack) error {
	switch instruction {
	case "sa":
		a.Swap()
	case "sb":
		b.Swap()
	case "ss":
		a.Swap()
		b.Swap()
	case "pa":
		if len(b.elements) == 0 {
			return fmt.Errorf("error: cannot pop from empty stack b")
		}
		a.Push(b.Pop())
	case "pb":
		if len(a.elements) == 0 {
			return fmt.Errorf("error: cannot pop from empty stack a")
		}
		b.Push(a.Pop())
	case "ra":
		a.Rotate()
	case "rb":
		b.Rotate()
	case "rr":
		a.Rotate()
		b.Rotate()
	case "rra":
		a.ReverseRotate()
	case "rrb":
		b.ReverseRotate()
	case "rrr":
		a.ReverseRotate()
		b.ReverseRotate()
	default:
		return fmt.Errorf("error: invalid instruction %s", instruction)
	}
	return nil
}

func main() {
	if len(os.Args) < 2 {
		return
	}

	a, err := parseArguments(strings.Split(os.Args[1], " "))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		return
	}
	b := &Stack{}

	var instructions []string
	for {
		var instruction string
		if _, err := fmt.Scanln(&instruction); err != nil {
			break
		}
		instructions = append(instructions, instruction)
	}

	for _, instruction := range instructions {
		if err := executeInstruction(instruction, a, b); err != nil {
			fmt.Fprintln(os.Stderr, "Error")
			return
		}
	}

	if a.IsSorted() && len(b.elements) == 0 {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}

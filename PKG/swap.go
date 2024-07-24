package functions

import "fmt"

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

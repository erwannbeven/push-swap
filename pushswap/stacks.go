package pushswap

import "fmt"

type Stacks struct {
	A, B []int
}

func New(a []int) *Stacks {
	return &Stacks{A: a, B: []int{}}
}

// --- opérations de base sur UNE pile ---

func swap(s []int) {
	if len(s) >= 2 {
		s[0], s[1] = s[1], s[0]
	}
}

// rotate : le premier devient le dernier
func rotate(s []int) {
	if len(s) < 2 {
		return
	}
	first := s[0]
	copy(s, s[1:])
	s[len(s)-1] = first
}

// reverseRotate : le dernier devient le premier
func reverseRotate(s []int) {
	if len(s) < 2 {
		return
	}
	last := s[len(s)-1]
	copy(s[1:], s[:len(s)-1])
	s[0] = last
}

// push : déplace le sommet de from vers le sommet de to
func push(from, to *[]int) {
	if len(*from) == 0 {
		return
	}
	v := (*from)[0]
	*from = (*from)[1:]
	*to = append([]int{v}, *to...)
}

// Exec exécute UNE instruction.
func (s *Stacks) Exec(instr string) error {
	switch instr {
	case "pa":
		push(&s.B, &s.A)
	case "pb":
		push(&s.A, &s.B)
	case "sa":
		swap(s.A)
	case "sb":
		swap(s.B)
	case "ss":
		swap(s.A)
		swap(s.B)
	case "ra":
		rotate(s.A)
	case "rb":
		rotate(s.B)
	case "rr":
		rotate(s.A)
		rotate(s.B)
	case "rra":
		reverseRotate(s.A)
	case "rrb":
		reverseRotate(s.B)
	case "rrr":
		reverseRotate(s.A)
		reverseRotate(s.B)
	default:
		return fmt.Errorf("unknown instruction %q", instr)
	}
	return nil
}

// IsSorted : a est triée croissante ET b est vide.
func (s *Stacks) IsSorted() bool {
	if len(s.B) != 0 {
		return false
	}
	for i := 1; i < len(s.A); i++ {
		if s.A[i-1] > s.A[i] {
			return false
		}
	}
	return true
}

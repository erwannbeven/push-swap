package pushswap

import (
	"bufio"
	"io"
)

// ReadInstructions lit une instruction par ligne et ignore les lignes vides.
func ReadInstructions(r io.Reader) ([]string, error) {
	var instrs []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if line := scanner.Text(); line != "" {
			instrs = append(instrs, line)
		}
	}
	return instrs, scanner.Err()
}

// Run exécute les instructions dans l'ordre et s'arrête à la première invalide.
func (s *Stacks) Run(instrs []string) error {
	for _, instr := range instrs {
		if err := s.Exec(instr); err != nil {
			return err
		}
	}
	return nil
}

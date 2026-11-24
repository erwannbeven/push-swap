package pushswap

import (
	"errors"
	"strconv"
	"strings"
)

// ErrInvalid signale un argument qui n'est pas un entier ou un doublon.
// Le message "Error" attendu par le sujet est écrit par les programmes (main).
var ErrInvalid = errors.New("invalid input")

// Parse convertit les arguments en entiers et vérifie qu'ils sont valides.
// Le premier entier est le sommet de la pile.
func Parse(args []string) ([]int, error) {
	nums, err := toInts(args)
	if err != nil {
		return nil, err
	}
	if err := checkDuplicates(nums); err != nil {
		return nil, err
	}
	return nums, nil
}

// toInts découpe chaque argument en mots et convertit chacun en entier.
func toInts(args []string) ([]int, error) {
	var nums []int
	for _, arg := range args {
		for _, field := range strings.Fields(arg) {
			n, err := strconv.Atoi(field)
			if err != nil {
				return nil, ErrInvalid
			}
			nums = append(nums, n)
		}
	}
	return nums, nil
}

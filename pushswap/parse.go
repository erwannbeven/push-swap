package pushswap

import (
	"errors"
	"strconv"
	"strings"
)

var ErrInvalid = errors.New("Error")

// Parse transforme les arguments en une liste d'entiers.
// Le premier entier est le sommet de la pile.
func Parse(args []string) ([]int, error) {
	seen := make(map[int]bool)
	var nums []int

	for _, arg := range args {
		for _, field := range strings.Fields(arg) {
			n, err := strconv.Atoi(field)
			if err != nil || seen[n] {
				return nil, ErrInvalid
			}
			seen[n] = true
			nums = append(nums, n)
		}
	}
	return nums, nil
}

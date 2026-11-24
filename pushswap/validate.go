package pushswap

// checkDuplicates renvoie ErrInvalid si une valeur apparaît deux fois.
func checkDuplicates(nums []int) error {
	seen := make(map[int]bool, len(nums))
	for _, n := range nums {
		if seen[n] {
			return ErrInvalid
		}
		seen[n] = true
	}
	return nil
}

package pushswap

import "sort"

// sorter exécute les instructions ET les enregistre pour les afficher ensuite.
type sorter struct {
	st  *Stacks
	out []string
}

func (s *sorter) do(instr string) {
	s.st.Exec(instr)
	s.out = append(s.out, instr)
}

// Sort renvoie la liste d'instructions qui trie nums.
func Sort(nums []int) []string {
	s := &sorter{st: New(ranks(nums))}
	if s.st.IsSorted() {
		return nil
	}
	switch n := len(nums); {
	case n == 2:
		s.do("sa")
	case n == 3:
		s.sort3()
	case n <= 5:
		s.sortSmall()
	default:
		s.radix()
	}
	return s.out
}

// ranks remplace chaque nombre par son rang : [40 -5 12] -> [2 0 1]
func ranks(nums []int) []int {
	sorted := append([]int{}, nums...)
	sort.Ints(sorted)
	rank := make(map[int]int, len(sorted))
	for i, v := range sorted {
		rank[v] = i
	}
	res := make([]int, len(nums))
	for i, v := range nums {
		res[i] = rank[v]
	}
	return res
}

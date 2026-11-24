package pushswap

import "sort"

// sorter exécute les instructions ET les enregistre.
type sorter struct {
	st  *Stacks
	out []string
}

func (s *sorter) do(instr string) {
	s.st.Exec(instr)
	s.out = append(s.out, instr)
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

// sort3 trie 3 éléments en 2 instructions maximum.
func (s *sorter) sort3() {
	a, b, c := s.st.A[0], s.st.A[1], s.st.A[2]
	switch {
	case a < b && b < c: // 1 2 3 : rien
	case a > b && b < c && a < c: // 2 1 3
		s.do("sa")
	case a > b && b > c: // 3 2 1
		s.do("sa")
		s.do("rra")
	case a > b && b < c && a > c: // 3 1 2
		s.do("ra")
	case a < b && b > c && a < c: // 1 3 2
		s.do("sa")
		s.do("ra")
	default: // 2 3 1
		s.do("rra")
	}
}

// sortSmall (4 ou 5 éléments) : on envoie les plus petits dans b,
// on trie les 3 restants, puis on les ramène.
func (s *sorter) sortSmall() {
	for len(s.st.A) > 3 {
		s.pushMin()
	}
	s.sort3()
	for len(s.st.B) > 0 {
		s.do("pa")
	}
}

// pushMin amène le minimum de a au sommet (par le chemin le plus court) puis fait pb.
func (s *sorter) pushMin() {
	a := s.st.A
	idx := 0
	for i, v := range a {
		if v < a[idx] {
			idx = i
		}
	}
	if idx <= len(a)/2 {
		for i := 0; i < idx; i++ {
			s.do("ra")
		}
	} else {
		for i := 0; i < len(a)-idx; i++ {
			s.do("rra")
		}
	}
	s.do("pb")
}

// radix : tri par bits sur les rangs (0..n-1).
func (s *sorter) radix() {
	n := len(s.st.A)
	maxBits := 0
	for (n-1)>>maxBits != 0 {
		maxBits++
	}
	for bit := 0; bit < maxBits; bit++ {
		for i := 0; i < n; i++ {
			if (s.st.A[0]>>bit)&1 == 1 {
				s.do("ra") // bit à 1 : on garde dans a
			} else {
				s.do("pb") // bit à 0 : on envoie dans b
			}
		}
		for len(s.st.B) > 0 {
			s.do("pa")
		}
		if s.st.IsSorted() {
			return
		}
	}
}

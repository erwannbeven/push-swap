package pushswap

// radix trie par bits les rangs 0..n-1 (tri non comparatif).
// À chaque passe, les bits à 0 vont dans b et ceux à 1 restent dans a.
func (s *sorter) radix() {
	n := len(s.st.A)
	maxBits := 0
	for (n-1)>>maxBits != 0 {
		maxBits++
	}
	for bit := 0; bit < maxBits; bit++ {
		for i := 0; i < n; i++ {
			if (s.st.A[0]>>bit)&1 == 1 {
				s.do("ra")
			} else {
				s.do("pb")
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

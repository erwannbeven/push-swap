package pushswap

// sort3 trie 3 éléments en 2 instructions maximum.
func (s *sorter) sort3() {
	a, b, c := s.st.A[0], s.st.A[1], s.st.A[2]
	switch {
	case a < b && b < c: // 1 2 3 : déjà trié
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

// sortSmall trie 4 ou 5 éléments : on envoie les plus petits dans b,
// on trie les 3 restants, puis on ramène b dans a.
func (s *sorter) sortSmall() {
	for len(s.st.A) > 3 {
		s.pushMin()
	}
	s.sort3()
	for len(s.st.B) > 0 {
		s.do("pa")
	}
}

// pushMin amène le minimum de a au sommet par le chemin le plus court, puis fait pb.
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

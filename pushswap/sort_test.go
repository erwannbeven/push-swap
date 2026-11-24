package pushswap

import (
	"math/rand"
	"testing"
)

func TestSortAlwaysSorts(t *testing.T) {
	for n := 0; n <= 100; n++ {
		nums := rand.Perm(n)
		st := New(append([]int{}, nums...))
		for _, in := range Sort(nums) {
			if err := st.Exec(in); err != nil {
				t.Fatalf("instruction invalide %q", in)
			}
		}
		if !st.IsSorted() {
			t.Fatalf("n=%d : pas trié pour %v", n, nums)
		}
	}
}

package pushswap

import (
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

// apply exécute les instructions sur nums et indique si a est triée et b vide.
func apply(t *testing.T, nums []int, instrs []string) bool {
	t.Helper()
	st := New(append([]int{}, nums...))
	if err := st.Run(instrs); err != nil {
		t.Fatalf("instruction invalide : %v", err)
	}
	return st.IsSorted()
}

func TestParseEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []int
		wantErr bool
	}{
		{"aucun argument", []string{}, nil, false},
		{"argument vide", []string{""}, nil, false},
		{"une seule valeur", []string{"42"}, []int{42}, false},
		{"négatifs", []string{"-3 0 5"}, []int{-3, 0, 5}, false},
		{"plusieurs arguments", []string{"3", "1 2"}, []int{3, 1, 2}, false},
		{"espaces multiples", []string{"  1   2 "}, []int{1, 2}, false},
		{"non entier", []string{"1 abc"}, nil, true},
		{"décimal", []string{"1.5"}, nil, true},
		{"doublon", []string{"1 2 1"}, nil, true},
		{"doublon entre arguments", []string{"1", "1"}, nil, true},
		{"dépassement d'entier", []string{"99999999999999999999"}, nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.args)
			if (err != nil) != tc.wantErr {
				t.Fatalf("erreur = %v, attendue : %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCheckDuplicates(t *testing.T) {
	if err := checkDuplicates([]int{1, 2, 3}); err != nil {
		t.Errorf("pas de doublon, erreur inattendue : %v", err)
	}
	if err := checkDuplicates([]int{1, 2, 1}); err == nil {
		t.Error("le doublon devrait être détecté")
	}
}

func TestExecOnEmptyAndTinyStacks(t *testing.T) {
	all := []string{"pa", "pb", "sa", "sb", "ss", "ra", "rb", "rr", "rra", "rrb", "rrr"}
	for _, in := range all {
		empty := New([]int{})
		if err := empty.Exec(in); err != nil {
			t.Errorf("%s sur piles vides : %v", in, err)
		}
		if len(empty.A) != 0 || len(empty.B) != 0 {
			t.Errorf("%s sur piles vides a modifié les piles", in)
		}

		one := New([]int{7})
		if err := one.Exec(in); err != nil {
			t.Errorf("%s sur une pile d'un élément : %v", in, err)
		}
		if len(one.A)+len(one.B) != 1 {
			t.Errorf("%s a perdu ou dupliqué l'élément", in)
		}
	}
}

func TestSortEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		nums []int
	}{
		{"liste vide", nil},
		{"une valeur", []int{7}},
		{"deux valeurs inversées", []int{2, 1}},
		{"déjà triée", []int{1, 2, 3, 4, 5}},
		{"ordre inverse", []int{5, 4, 3, 2, 1}},
		{"négatifs", []int{-3, 10, -50, 0}},
		{"bornes int", []int{math.MaxInt, 0, math.MinInt}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !apply(t, tc.nums, Sort(tc.nums)) {
				t.Errorf("pas trié pour %v", tc.nums)
			}
		})
	}
}

func TestSortAlreadySortedIsEmpty(t *testing.T) {
	for n := 0; n <= 20; n++ {
		sorted := make([]int, n)
		for i := range sorted {
			sorted[i] = i
		}
		if got := Sort(sorted); len(got) != 0 {
			t.Errorf("n=%d : liste triée, instructions inutiles %v", n, got)
		}
	}
}

func TestSortManySizes(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 5, 6, 7, 10, 50, 100, 500} {
		for run := 0; run < 20; run++ {
			nums := rand.Perm(n)
			for i := range nums {
				nums[i] -= n / 2 // mélange de valeurs négatives et positives
			}
			if !apply(t, nums, Sort(nums)) {
				t.Fatalf("n=%d : pas trié pour %v", n, nums)
			}
		}
	}
}

func TestReadInstructions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"vide", "", nil},
		{"lignes vides ignorées", "sa\n\nra\n", []string{"sa", "ra"}},
		{"sans retour final", "pb", []string{"pb"}},
		{"fins de ligne Windows", "sa\r\nrb\r\n", []string{"sa", "rb"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ReadInstructions(strings.NewReader(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRunRejectsBadInstructions(t *testing.T) {
	for _, bad := range []string{"xyz", "SA", "sa ", "pa pb", "s"} {
		st := New([]int{2, 1})
		if err := st.Run([]string{"sa", bad}); err == nil {
			t.Errorf("l'instruction %q devrait être rejetée", bad)
		}
	}
}

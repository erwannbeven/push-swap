package pushswap

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := Parse([]string{"2 1 3"})
	if err != nil || !reflect.DeepEqual(got, []int{2, 1, 3}) {
		t.Errorf("Parse valide : got %v, err %v", got, err)
	}
	if _, err := Parse([]string{"0 one 2"}); err == nil {
		t.Error("Parse devrait échouer sur un non-entier")
	}
	if _, err := Parse([]string{"1 2 1"}); err == nil {
		t.Error("Parse devrait échouer sur un doublon")
	}
}

func TestExec(t *testing.T) {
	s := New([]int{2, 1, 3})

	s.Exec("sa")
	if !reflect.DeepEqual(s.A, []int{1, 2, 3}) {
		t.Errorf("sa : got %v", s.A)
	}

	s.Exec("pb")
	if !reflect.DeepEqual(s.A, []int{2, 3}) || !reflect.DeepEqual(s.B, []int{1}) {
		t.Errorf("pb : A=%v B=%v", s.A, s.B)
	}

	s.Exec("ra")
	if !reflect.DeepEqual(s.A, []int{3, 2}) {
		t.Errorf("ra : got %v", s.A)
	}

	s.Exec("rra")
	if !reflect.DeepEqual(s.A, []int{2, 3}) {
		t.Errorf("rra : got %v", s.A)
	}

	if err := s.Exec("xyz"); err == nil {
		t.Error("une instruction inconnue devrait renvoyer une erreur")
	}
}

func TestIsSorted(t *testing.T) {
	if !New([]int{1, 2, 3}).IsSorted() {
		t.Error("[1 2 3] devrait être triée")
	}
	if New([]int{2, 1, 3}).IsSorted() {
		t.Error("[2 1 3] ne devrait pas être triée")
	}
}

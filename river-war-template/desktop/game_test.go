package main

import "testing"

func TestFleet(t *testing.T) {
	f := fleet{size: 20, lengths: []int{3, 2, 1}}
	if f.place(0) != nil || f.place(3) == nil || f.place(19) == nil {
		t.Fatal("Ошибка проверки границ или зазора")
	}
	if f.place(5) != nil || f.place(10) != nil || f.placement() != "3:0 2:5 1:10" {
		t.Fatal(f.placement())
	}
	if f.board() != "***  **   *         " {
		t.Fatal(f.board())
	}
}

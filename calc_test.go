package repscratch

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Fatalf("Add(2, 3) = %d", got)
	}
}

func TestSub(t *testing.T) {
	if got := Sub(2, 3); got != -1 {
		t.Fatalf("Sub(2, 3) = %d", got)
	}
}

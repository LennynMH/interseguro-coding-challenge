package domain

import "testing"

func TestValidate_OK(t *testing.T) {
	err := Validate(Matrix{{1, 2}, {3, 4}})
	if err != nil {
		t.Fatalf("esperaba nil, got %v", err)
	}
}

func TestValidate_Empty(t *testing.T) {
	if err := Validate(Matrix{}); err != ErrEmptyMatrix {
		t.Fatalf("esperaba ErrEmptyMatrix, got %v", err)
	}
}

func TestValidate_NonRectangular(t *testing.T) {
	err := Validate(Matrix{{1, 2}, {3}})
	if err == nil {
		t.Fatal("esperaba error")
	}
}

func TestDims(t *testing.T) {
	rows, cols := Dims(Matrix{{1, 2, 3}, {4, 5, 6}})
	if rows != 2 || cols != 3 {
		t.Fatalf("dims=%d,%d", rows, cols)
	}
}

package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestPerimeter(t *testing.T) {
	rectangle := Rectangle(10.556, 10.0)
	got := Perimeter(rectangle)
	want := 41.112

	// Allow a relative fraction difference of 1e-9 and absolute margin of 0
	opt := cmpopts.EquateApprox(1e-9, 0)

	if !cmp.Equal(got, want, opt) {
		t.Errorf("got %.2f want %.2f", got, want)
	}
}

func TestArea(t *testing.T) {
	rectangle := Rectangle(12.312, 10.0)
	got := Area(rectangle)
	want := 123.12

	opt := cmpopts.EquateApprox(1e-9, 0)

	if !cmp.Equal(got, want, opt) {
		t.Errorf("got %.2f want %.2f", got, want)
	}
}

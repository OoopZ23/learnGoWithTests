package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// func TestPerimeter(t *testing.T) {
// 	t.Run("rectangles", func(t *testing.T) {
// 		rectangle := Rectangle{10.556, 10.0}
// 		got := rectangle.Perimeter()
// 		want := 41.112

// 		// Allow a relative fraction difference of 1e-9 and absolute margin of 0
// 		opt := cmpopts.EquateApprox(1e-9, 0)

// 		if !cmp.Equal(got, want, opt) {
// 			t.Errorf("got %g want %g", got, want)
// 		}
// 	})

// }

// func TestArea(t *testing.T) {

// 	checkArea := func(t testing.TB, shape Shape, want float64) {
// 		t.Helper()
// 		got := shape.Area()
// 		opt := cmpopts.EquateApprox(1e-9, 0)

// 		if !cmp.Equal(got, want, opt) {
// 			t.Errorf("got %g want %g", got, want)
// 		}
// 	}

// 	t.Run("rectangles", func(t *testing.T) {
// 		rectangle := Rectangle{12.312, 10.0}
// 		checkArea(t, rectangle, 123.12)

// 	})
// 	t.Run("circles", func(t *testing.T) {
// 		circle := Circle{10}
// 		checkArea(t, circle, 314.1592653589793)
// 	})
// }

func TestArea(t *testing.T) {

	areaTests := []struct {
		shape Shape
		want  float64
	}{
		{Rectangle{12.312, 10.0}, 123.12},
		{Circle{10}, 314.1592653589793},
		{Triangle{12, 6}, 36.0},
	}

	for _, tt := range areaTests {
		got := tt.shape.Area()
		opt := cmpopts.EquateApprox(1e-9, 0)

		if !cmp.Equal(got, tt.want, opt) {
			t.Errorf("got %g want %g", got, tt.want)
		}
	}

}

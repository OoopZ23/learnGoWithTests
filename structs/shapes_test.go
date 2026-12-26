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
		name    string
		shape   Shape
		hasArea float64
	}{
		{name: "Rectangle", shape: Rectangle{Width: 12.312, Height: 10.0}, hasArea: 123.12},
		{name: "Circle", shape: Circle{Radius: 10}, hasArea: 314.1592653589793},
		{name: "Triangle", shape: Triangle{Base: 12, Height: 6}, hasArea: 36.0},
	}

	for _, tt := range areaTests {
		// using tt.name from the case to use it as the `t.Run` test name
		t.Run(tt.name, func(t *testing.T) {
			got := tt.shape.Area()
			opt := cmpopts.EquateApprox(1e-9, 0)
			if !cmp.Equal(got, tt.hasArea, opt) {
				t.Errorf("%#v got %g want %g", tt.shape, got, tt.hasArea)
			}
		})

	}

}

package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestAreaAndPerimeter(t *testing.T) {

	areaPerimiterTests := []struct {
		name         string
		shape        Shape
		hasArea      float64
		hasPerimeter float64
	}{
		{name: "Rectangle", shape: Rectangle{Width: 12.312, Height: 10.0}, hasArea: 123.12, hasPerimeter: 44.624},
		{name: "Circle", shape: Circle{Radius: 10}, hasArea: 314.1592653589793, hasPerimeter: 62.83185307179586},
		{name: "Triangle", shape: Triangle{Base: 15, Height: 11.2, SideA: 14, SideC: 13}, hasArea: 84.0, hasPerimeter: 42},
	}

	for _, tt := range areaPerimiterTests {
		// using tt.name from the case to use it as the `t.Run` test name
		t.Run(tt.name, func(t *testing.T) {
			got := tt.shape.Area()
			opt := cmpopts.EquateApprox(1e-9, 0)
			if !cmp.Equal(got, tt.hasArea, opt) {
				t.Errorf("%#v got %g want %g area", tt.shape, got, tt.hasArea)
			}
		})

		t.Run(tt.name, func(t *testing.T) {
			got := tt.shape.Perimeter()
			opt := cmpopts.EquateApprox(1e-9, 0)
			if !cmp.Equal(got, tt.hasPerimeter, opt) {
				t.Errorf("%#v got %g want %g perimeter", tt.shape, got, tt.hasPerimeter)
			}
		})
	}

}

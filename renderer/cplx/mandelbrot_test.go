package cplx

import (
	"testing"

	"github.com/tisnik/svitava-go/deepimage"
	"github.com/tisnik/svitava-go/params"
)

func TestCalcMandelbrotCorners(t *testing.T) {
	// Test case 1: Points outside Mandelbrot set (should escape quickly)
	params := params.FractalParameter{
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: 100,
		Bailout: 4,
		Cx0:     0.0,
		Cy0:     0.0,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}

	image, err := deepimage.New(10, 10)
	if err != nil {
		t.Fail()
	}

	CalcMandelbrot(params, image)

	// Check escape time for pixel in corners
	if image.I[0][0] != 1 {
		t.Errorf("Expected escape time 1, got %d", image.I[0][0])
	}

	// Check escape time for pixel in corners
	if image.I[9][0] != 1 {
		t.Errorf("Expected escape time 1, got %d", image.I[9][0])
	}

	// Check escape time for pixel in corners
	if image.I[0][9] != 1 {
		t.Errorf("Expected escape time 1, got %d", image.I[0][9])
	}

	// Check escape time for pixel in corners
	if image.I[9][9] != 1 {
		t.Errorf("Expected escape time 1, got %d", image.I[9][9])
	}
}

func TestCalcMandelbrotCenter(t *testing.T) {
	// Test case 2: Point inside Mandelbrot set (should take more iterations)
	params := params.FractalParameter{
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: 100,
		Bailout: 4,
		Cx0:     0.0,
		Cy0:     0.0,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}

	image, err := deepimage.New(10, 10)
	if err != nil {
		t.Fail()
	}

	CalcMandelbrot(params, image)

	// Check escape time for pixel in the center
	if image.I[5][5] != 100 {
		t.Errorf("Expected escape time 100, got %d", image.I[5][5])
	}
}

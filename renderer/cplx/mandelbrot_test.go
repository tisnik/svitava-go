//
//  (C) Copyright 2024, 2026  Pavel Tisnovsky
//
//  All rights reserved. This program and the accompanying materials
//  are made available under the terms of the Eclipse Public License v1.0
//  which accompanies this distribution, and is available at
//  http://www.eclipse.org/legal/epl-v10.html
//
//  Contributors:
//      Pavel Tisnovsky
//

package cplx_test

import (
	"testing"

	"github.com/tisnik/svitava-go/deepimage"
	"github.com/tisnik/svitava-go/params"
	"github.com/tisnik/svitava-go/renderer/cplx"
)

const (
	testImageWidth  = 10
	testImageHeight = 10
)

// Returns standard parameters for Mandelbrot fractal generation.
//
// These parameters define the coordinate range, maximum iterations,
// bailout value, and color palette used in tests.
func getStandardMandelbrotFractalParameters() params.FractalParameter {
	return params.FractalParameter{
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
}

// Creates a new DeepImage instance with specified constant size.
//
// Fails the test if image creation fails.
func mustCreateDeepImage(t *testing.T) deepimage.Image {
	image, err := deepimage.New(testImageWidth, testImageHeight)
	if err != nil {
		t.Fail()
	}
	return image
}

// Verify that the pixel at (x, y) has the expected escape time value
func checkPixelValue(t *testing.T, image deepimage.Image, x, y int, value int) {
	if image.I[y][x] != deepimage.IPixel(value) {
		t.Errorf("Expected escape time %d at (%d,%d), got %d", value, x, y, image.I[0][0])
	}
}

// Check escape time for pixel in corners.
//
// This helper function verifies that all four corner pixels of the image
// have an escape time of 1, confirming they are outside the Mandelbrot set.
func checkCorners(t *testing.T, image deepimage.Image) {
	checkPixelValue(t, image, 0, 0, 1)
	checkPixelValue(t, image, testImageWidth-1, 0, 1)
	checkPixelValue(t, image, 0, testImageHeight-1, 1)
	checkPixelValue(t, image, testImageWidth-1, testImageHeight-1, 1)
}

// Check escape time for pixel in corners.
//
// This test verifies that the four corner pixels of the generated image
// have an escape time of 1, indicating they are outside the Mandelbrot set.
func TestCalcMandelbrotCorners(t *testing.T) {
	// test case 1: Points outside Mandelbrot set (should escape quickly)
	params := getStandardMandelbrotFractalParameters()

	// construct image to where the fractal should be rendered
	image := mustCreateDeepImage(t)

	// render the fractal
	cplx.CalcMandelbrot(params, image)

	// check escape time for pixel in corners
	checkCorners(t, image)
}

// Check escape time for pixel in center of the Mandelbrot set.
func TestCalcMandelbrotCenter(t *testing.T) {
	// Test case 2: Point inside Mandelbrot set (should take more iterations)
	params := getStandardMandelbrotFractalParameters()

	// construct image to where the fractal should be rendered
	image := mustCreateDeepImage(t)

	// render the fractal
	cplx.CalcMandelbrot(params, image)

	// check escape time for pixel in the center
	checkPixelValue(t, image, testImageWidth/2, testImageHeight/2, 100)
}

// Check escape time for pixel in corners.
//
// This test verifies that the four corner pixels of the generated image
// have an escape time of 1, indicating they are outside the Mandelbrot set.
func TestCalcMandelbrotComplexCorners(t *testing.T) {
	// test case 1: Points outside Mandelbrot set (should escape quickly)
	params := getStandardMandelbrotFractalParameters()

	// construct image to where the fractal should be rendered
	image := mustCreateDeepImage(t)

	// render the fractal
	cplx.CalcMandelbrotComplex(params, image)

	// check escape time for pixel in corners
	checkCorners(t, image)
}

// Check escape time for pixel in center of the Mandelbrot set.
func TestCalcMandelbrotComplexCenter(t *testing.T) {
	// Test case 2: Point inside Mandelbrot set (should take more iterations)
	params := getStandardMandelbrotFractalParameters()

	// construct image to where the fractal should be rendered
	image := mustCreateDeepImage(t)

	// render the fractal
	cplx.CalcMandelbrotComplex(params, image)

	// check escape time for pixel in the center
	checkPixelValue(t, image, testImageWidth/2, testImageHeight/2, 100)
}

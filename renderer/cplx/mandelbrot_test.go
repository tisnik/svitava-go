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

package cplx

import (
	"testing"

	"github.com/tisnik/svitava-go/deepimage"
	"github.com/tisnik/svitava-go/params"
)

const (
	testImageWidth  = 10
	testImageHeight = 10
)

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

func mustCreateDeepImage(t *testing.T) deepimage.Image {
	image, err := deepimage.New(10, 10)
	if err != nil {
		t.Fail()
	}
	return image
}

func checkPixelValue(t *testing.T, image deepimage.Image, x, y int, value int) {
	if image.I[y][x] != deepimage.IPixel(value) {
		t.Errorf("Expected escape time %d, got %d", value, image.I[0][0])
	}
}

func checkCorners(t *testing.T, image deepimage.Image) {
	// Check escape time for pixel in corners
	checkPixelValue(t, image, 0, 0, 1)
	checkPixelValue(t, image, testImageWidth-1, 0, 1)
	checkPixelValue(t, image, 0, testImageHeight-1, 1)
	checkPixelValue(t, image, testImageWidth-1, testImageHeight-1, 1)
}

// Check escape time for pixel in corners
func TestCalcMandelbrotCorners(t *testing.T) {
	// Test case 1: Points outside Mandelbrot set (should escape quickly)
	params := getStandardMandelbrotFractalParameters()
	image := mustCreateDeepImage(t)

	CalcMandelbrot(params, image)

	// Check escape time for pixel in corners
	checkCorners(t, image)
}

func TestCalcMandelbrotCenter(t *testing.T) {
	// Test case 2: Point inside Mandelbrot set (should take more iterations)
	params := getStandardMandelbrotFractalParameters()
	image := mustCreateDeepImage(t)

	CalcMandelbrot(params, image)

	// Check escape time for pixel in the center
	checkPixelValue(t, image, testImageWidth/2, testImageHeight/2, 100)
}

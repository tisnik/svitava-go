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
)

const (
	testImageWidth  = 10
	testImageHeight = 10
)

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
		t.Errorf("Expected escape time %d at (%d,%d), got %d", value, x, y, image.I[y][x])
	}
}

// Check escape time for pixel in corners.
//
// This helper function verifies that all four corner pixels of the image
// have an escape time of 1, confirming they are outside the Julia set.
func checkCorners(t *testing.T, image deepimage.Image, expectedValue int) {
	checkPixelValue(t, image, 0, 0, expectedValue)
	checkPixelValue(t, image, testImageWidth-1, 0, expectedValue)
	checkPixelValue(t, image, 0, testImageHeight-1, expectedValue)
	checkPixelValue(t, image, testImageWidth-1, testImageHeight-1, expectedValue)
}

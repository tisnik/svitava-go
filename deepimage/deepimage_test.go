//
//  (C) Copyright 2026  Pavel Tisnovsky
//
//  All rights reserved. This program and the accompanying materials
//  are made available under the terms of the Eclipse Public License v1.0
//  which accompanies this distribution, and is available at
//  http://www.eclipse.org/legal/epl-v10.html
//
//  Contributors:
//      Pavel Tisnovsky
//

package deepimage_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/tisnik/svitava-go/deepimage"
	"github.com/tisnik/svitava-go/palettes"
)

// TestNew verifies that New creates an image with the requested resolution,
// correctly sized component images, and no RGBA representation initially.
func TestNew(t *testing.T) {
	img, err := deepimage.New(3, 2)
	if err != nil {
		t.Fatalf("New returned an unexpected error: %v", err)
	}

	if img.Resolution != (deepimage.Resolution{Width: 3, Height: 2}) {
		t.Fatalf("unexpected resolution: %#v", img.Resolution)
	}
	if len(img.Z) != 2 || len(img.R) != 2 || len(img.I) != 2 {
		t.Fatalf("unexpected image heights: Z=%d R=%d I=%d", len(img.Z), len(img.R), len(img.I))
	}
	for y := 0; y < 2; y++ {
		if len(img.Z[y]) != 3 || len(img.R[y]) != 3 || len(img.I[y]) != 3 {
			t.Fatalf("unexpected row width at y=%d: Z=%d R=%d I=%d", y, len(img.Z[y]), len(img.R[y]), len(img.I[y]))
		}
	}
	if img.RGBA != nil {
		t.Fatal("new image should not have an RGBA representation")
	}
}

// TestNewRejectsInvalidResolution verifies that New returns an error for
// zero-sized dimensions and dimensions that exceed the supported range.
func TestNewRejectsInvalidResolution(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height uint
	}{
		{"zero width", 0, 1},
		{"zero height", 1, 0},
		{"width too large", 65536, 1},
		{"height too large", 1, 65536},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := deepimage.New(tc.width, tc.height); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

// TestRImage2IImage verifies that RImage2IImage scales real-valued pixels
// into intensity values and records each pixel's coordinates in Z.
func TestRImage2IImage(t *testing.T) {
	img, err := deepimage.New(3, 2)
	if err != nil {
		t.Fatal(err)
	}
	img.R = deepimage.RImage{
		{deepimage.RPixel(-1), deepimage.RPixel(0), deepimage.RPixel(1)},
		{deepimage.RPixel(0), deepimage.RPixel(1), deepimage.RPixel(3)},
	}

	img.RImage2IImage()
	want := [][]deepimage.IPixel{{0, 63, 127}, {63, 127, 255}}
	for y := range want {
		for x := range want[y] {
			if img.I[y][x] != want[y][x] {
				t.Errorf("I[%d][%d] = %d, want %d", y, x, img.I[y][x], want[y][x])
			}
			if img.Z[y][x] != deepimage.ZPixel(complex(float32(x), float32(y))) {
				t.Errorf("Z[%d][%d] = %v, want (%d+%di)", y, x, img.Z[y][x], x, y)
			}
		}
	}
}

// TestRImage2IImageWithFactor verifies that RImage2IImageWithFactor uses the
// supplied factor when scaling real-valued pixels into intensity values.
func TestRImage2IImageWithFactor(t *testing.T) {
	img, err := deepimage.New(3, 1)
	if err != nil {
		t.Fatal(err)
	}
	img.R[0] = []deepimage.RPixel{0, 1, 2}

	img.RImage2IImageWithFactor(2)
	want := []deepimage.IPixel{0, 63, 127}
	for x, expected := range want {
		if img.I[0][x] != expected {
			t.Errorf("I[0][%d] = %d, want %d", x, img.I[0][x], expected)
		}
	}
}

// TestApplyPalette verifies that ApplyPalette converts intensity values into
// palette-colored, fully opaque RGBA pixels with the expected image bounds.
func TestApplyPalette(t *testing.T) {
	img, err := deepimage.New(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	img.I[0] = []deepimage.IPixel{0, 1}
	palette := palettes.Palette{{10, 20, 30}, {200, 150, 100}}

	img.ApplyPalette(palette)
	if img.RGBA == nil || img.RGBA.Bounds().Dx() != 2 || img.RGBA.Bounds().Dy() != 1 {
		t.Fatalf("unexpected RGBA image: %#v", img.RGBA)
	}
	for x, want := range []color.NRGBA{{10, 20, 30, 255}, {200, 150, 100, 255}} {
		if got := img.RGBA.NRGBAAt(x, 0); got != want {
			t.Errorf("RGBA pixel %d = %#v, want %#v", x, got, want)
		}
	}
}

// TestRImageMinMax verifies that MinMax returns the smallest and largest
// values in a populated image and the expected infinities for an empty image.
func TestRImageMinMax(t *testing.T) {
	image := deepimage.RImage{{deepimage.RPixel(4), deepimage.RPixel(-2)}, {deepimage.RPixel(7), deepimage.RPixel(1)}}
	min, max := image.MinMax(2, 2)
	if min != -2 || max != 7 {
		t.Fatalf("minMax = (%v, %v), want (-2, 7)", min, max)
	}

	empty := deepimage.RImage{}
	min, max = empty.MinMax(0, 0)
	if !math.IsInf(min, 1) || !math.IsInf(max, -1) {
		t.Fatalf("empty minMax = (%v, %v), want (+Inf, -Inf)", min, max)
	}
}

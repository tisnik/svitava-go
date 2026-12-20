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
	WIDTH   = 512
	HEIGHT  = 512
	MAXITER = 1000
)

// BenchmarkCalcMandelbrot benchmarks the Mandelbrot renderer using its default
// implementation for a 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcMandelbrot(b *testing.B) {
	params := params.FractalParameter{
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Cx0:     0.0,
		Cy0:     0.0,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcMandelbrot(params, image)
	}
}

// BenchmarkCalcMandelbrotComplex benchmarks the complex-number Mandelbrot
// renderer for a 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcMandelbrotComplex(b *testing.B) {
	params := params.FractalParameter{
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Cx0:     0.0,
		Cy0:     0.0,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcMandelbrotComplex(params, image)
	}
}

// BenchmarkCalcMandelbrotZ3 benchmarks the Z3 Mandelbrot renderer for a
// 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcMandelbrotZ3(b *testing.B) {
	params := params.FractalParameter{
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Cx0:     0.0,
		Cy0:     0.0,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcMandelbrotZ3(params, image)
	}
}

// BenchmarkCalcMandelbrotZ4 benchmarks the Z4 Mandelbrot renderer for a
// 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcMandelbrotZ4(b *testing.B) {
	params := params.FractalParameter{
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Cx0:     0.0,
		Cy0:     0.0,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcMandelbrotZ4(params, image)
	}
}

// BenchmarkCalcJuliaCx0Cy0 benchmarks Julia rendering with the constant
// c = 0 + 0i for a 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcJuliaCx0Cy0(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     0,
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcJulia(params, image)
	}
}

// BenchmarkCalcJuliaCx0Cy1 benchmarks Julia rendering with the constant
// c = 0 + 1i for a 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcJuliaCx0Cy1(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     1,
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcJulia(params, image)
	}
}

// BenchmarkCalcJuliaZ2pZCx0Cy0 benchmarks JuliaZ2pZ rendering with the constant
// c = 0 + 0i for a 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcJuliaZ2pZCx0Cy0(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     0,
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcJuliaZ2pZ(params, image)
	}
}

// BenchmarkCalcJuliaZ2pZCx0Cy1 benchmarks JuliaZ2pZ rendering with the constant
// c = 0 + 1i for a 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcJuliaZ2pZCx0Cy1(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     1,
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcJuliaZ2pZ(params, image)
	}
}

// BenchmarkCalcJuliaZ2mZCx0Cy0 benchmarks JuliaZ2mZ rendering with the constant
// c = 0 + 0i for a 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcJuliaZ2mZCx0Cy0(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     0,
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcJuliaZ2mZ(params, image)
	}
}

// BenchmarkCalcJuliaZ2mZCx0Cy1 benchmarks JuliaZ2mZ rendering with the constant
// c = 0 + 1i for a 512×512 image with up to 1000 iterations per pixel.
func BenchmarkCalcJuliaZ2mZCx0Cy1(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     1,
		Xmin:    -2.0,
		Ymin:    -2.0,
		Xmax:    2.0,
		Ymax:    2.0,
		Maxiter: MAXITER,
		Bailout: 4,
		Palette: params.Palette{
			Shift: 0,
			Slope: 1,
		},
	}
	image, err := deepimage.New(WIDTH, HEIGHT)
	if err != nil {
		b.Fail()
	}
	for i := 0; i < b.N; i++ {
		cplx.CalcJuliaZ2mZ(params, image)
	}
}

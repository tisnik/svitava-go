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

func BenchmarkCalcMandelbrot(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     0,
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

func BenchmarkCalcMandelbrotComplex(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     0,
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

func BenchmarkCalcJulia(b *testing.B) {
	params := params.FractalParameter{
		Cx0:     0,
		Cy0:     1,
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
		cplx.CalcJulia(params, image)
	}
}

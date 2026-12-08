//
//  (C) Copyright 2024, 2025  Pavel Tisnovsky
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
	"github.com/tisnik/svitava-go/deepimage"
	"github.com/tisnik/svitava-go/params"
)

// CalcMandelbrotZ4 calculates Mandelbrot set z=z^4+c into the provided ZPixels
// Calculations use complex numbers
func CalcMandelbrotZ4(
	params params.FractalParameter,
	image deepimage.Image) {

	stepX, stepY := getSteps(params, image)

	// map each pixel to a point c in the configured complex-plane bounds.
	cy := params.Ymin
	for y := uint(0); y < image.Resolution.Height; y++ {
		// start each row at the minimum X coordinate.
		cx := params.Xmin
		for x := uint(0); x < image.Resolution.Width; x++ {
			// start the recurrence at the configured initial value z₀.
			var c complex128 = complex(cx, cy)
			var z complex128 = complex(params.Cx0, params.Cy0)
			var i uint

			// compare |z|² with the configured bailout value before each update.
			for i < params.Maxiter {
				zx := real(z)
				zy := imag(z)
				if zx*zx+zy*zy > float64(params.Bailout) {
					break
				}
				z = z*z*z*z + c
				i++
			}

			// store the final complex value and the pixel's intensity index.
			image.Z[y][x] = deepimage.ZPixel(z)
			image.I[y][x] = deepimage.IPixel(calcIndex(params, i))

			// move to the next pixel's X coordinate.
			cx += stepX
		}
		// move to the next pixel's Y coordinate.
		cy += stepY
	}
}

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

// CalcJulia calculates the classic Julia fractal and stores the result in image.
//
// Each pixel represents a point z₀ in the complex plane, with its initial
// coordinates determined by the image dimensions and the Xmin, Xmax, Ymin, and
// Ymax values in params. For each point, CalcJulia repeatedly applies the
// Julia-set recurrence using the complex constant Cx0 + Cy0i. Iteration stops
// when the point's squared magnitude exceeds the Bailout value or Maxiter
// iterations have been performed.
//
// The final complex value for each pixel is stored in image.Z. The number of
// iterations is converted to an image intensity index and stored in image.I.
// CalcJulia writes into the supplied image; it does not allocate or return one.
func CalcJulia(
	params params.FractalParameter,
	image deepimage.Image) {

	stepX, stepY := getSteps(params, image)

	// start at the minimum Y coordinate and advance one row at a time.
	var zy0 float64 = params.Ymin
	for y := uint(0); y < image.Resolution.Height; y++ {
		// start each row at the minimum X coordinate.
		var zx0 float64 = params.Xmin
		for x := uint(0); x < image.Resolution.Width; x++ {
			// use the current pixel's complex-plane coordinates as z₀.
			var zx float64 = zx0
			var zy float64 = zy0
			var i uint

			// iterate z = z² + c until it escapes or reaches the iteration limit.
			for i < params.Maxiter {
				zx2 := zx * zx
				zy2 := zy * zy
				if zx2+zy2 > float64(params.Bailout) {
					break
				}
				zy = 2.0*zx*zy + params.Cy0
				zx = zx2 - zy2 + params.Cx0
				i++
			}

			// store the final complex value and the pixel's intensity index.
			image.Z[y][x] = deepimage.ZPixel(complex(zx, zy))
			image.I[y][x] = deepimage.IPixel(calcIndex(params, i))

			// move to the next pixel's X coordinate.
			zx0 += stepX
		}

		// move to the next row's Y coordinate.
		zy0 += stepY
	}
}

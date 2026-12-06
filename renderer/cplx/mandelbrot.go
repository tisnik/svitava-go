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

// CalcMandelbrot computes the Mandelbrot escape-time values for each pixel in
// image. It uses the parameter bounds and iteration settings in params, and
// stores each pixel's final complex value in image.Z and its color index in
// image.I. The image's pixel planes must be initialized to match its
// resolution.
//
// The final complex value for each pixel is stored in image.Z. The number of
// iterations is converted to an image intensity index and stored in image.I.
// CalcMandelbrot writes into the supplied image; it does not
// allocate or return one.
func CalcMandelbrot(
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
			zx := params.Cx0
			zy := params.Cy0
			var i uint

			// iterate z = z² + c until it escapes or reaches the iteration limit.
			for i < params.Maxiter {
				zx2 := zx * zx
				zy2 := zy * zy
				if zx2+zy2 > float64(params.Bailout) {
					break
				}
				zy = 2.0*zx*zy + cy
				zx = zx2 - zy2 + cx
				i++
			}

			// store the final complex value and the pixel's intensity index.
			image.Z[y][x] = deepimage.ZPixel(complex(zx, zy))
			image.I[y][x] = deepimage.IPixel(calcIndex(params, i))

			// move to the next pixel's X coordinate.
			cx += stepX
		}
		// move to the next pixel's Y coordinate.
		cy += stepY
	}
}

// CalcMandelbrotComplex computes the Mandelbrot escape-time values for each
// pixel in image using Go's complex-number arithmetic. It uses the parameter
// bounds and iteration settings in params, and stores each pixel's final
// complex value in image.Z and its color index in image.I. The image's pixel
// planes must be initialized to match its resolution.
func CalcMandelbrotComplex(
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
			c := complex(cx, cy)
			z := complex(params.Cx0, params.Cy0)
			var i uint

			// compare |z|² with the configured bailout value before each update.
			for i < params.Maxiter {
				zx := real(z)
				zy := imag(z)
				if zx*zx+zy*zy > float64(params.Bailout) {
					break
				}
				z = z*z + c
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

// CalcMandelbrotZ2pZ computes the escape-time values for the recurrence
// z = z² + z + c. It samples a fixed 3-by-3 region of the complex plane,
// starting at (-1.5, -1.5), and uses an escape threshold of |z|² > 4.
// Each pixel's final complex value is stored in image.Z and its color index
// in image.I. The image's pixel planes must be initialized to match its
// resolution; params supplies the initial z value and iteration settings.
func CalcMandelbrotZ2pZ(
	params params.FractalParameter,
	image deepimage.Image,
) {
	cy := -1.5
	for y := uint(0); y < image.Resolution.Height; y++ {
		cx := -1.5
		for x := uint(0); x < image.Resolution.Width; x++ {
			c := complex(cx, cy)
			z := complex(params.Cx0, params.Cy0)
			var i uint

			// iterate until the orbit escapes the fixed radius or reaches the limit.
			for i < params.Maxiter {
				zx := real(z)
				zy := imag(z)
				if zx*zx+zy*zy > 4.0 {
					break
				}
				z = z*z + z + c
				i++
			}

			image.Z[y][x] = deepimage.ZPixel(z)
			image.I[y][x] = deepimage.IPixel(calcIndex(params, i))
			cx += 3.0 / float64(image.Resolution.Width)
		}
		// move to the next row's Y coordinate.
		cy += 3.0 / float64(image.Resolution.Height)
	}
}

// CalcMandelbrotZ2mZ computes the escape-time values for the recurrence
// z = z² - z + c. It samples a fixed 3-by-3 region of the complex plane,
// starting at (-1.5, -1.5), and uses an escape threshold of |z|² > 4.
// Each pixel's final complex value is stored in image.Z and its color index
// in image.I. The image's pixel planes must be initialized to match its
// resolution; params supplies the initial z value and iteration settings.
func CalcMandelbrotZ2mZ(
	params params.FractalParameter,
	image deepimage.Image) {

	cy := -1.5
	for y := uint(0); y < image.Resolution.Height; y++ {
		cx := -1.5
		for x := uint(0); x < image.Resolution.Width; x++ {
			c := complex(cx, cy)
			z := complex(params.Cx0, params.Cy0)
			var i uint

			// iterate until the orbit escapes the fixed radius or reaches the limit.
			for i < params.Maxiter {
				zx := real(z)
				zy := imag(z)
				if zx*zx+zy*zy > 4.0 {
					break
				}
				z = z*z - z + c
				i++
			}

			image.Z[y][x] = deepimage.ZPixel(z)
			image.I[y][x] = deepimage.IPixel(calcIndex(params, i))
			cx += 3.0 / float64(image.Resolution.Width)
		}
		cy += 3.0 / float64(image.Resolution.Height)
	}
}

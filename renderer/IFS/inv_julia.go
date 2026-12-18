//
//  (C) Copyright 2025  Pavel Tisnovsky
//
//  All rights reserved. This program and the accompanying materials
//  are made available under the terms of the Eclipse Public License v1.0
//  which accompanies this distribution, and is available at
//  http://www.eclipse.org/legal/epl-v10.html
//
//  Contributors:
//      Pavel Tisnovsky
//

// Iterated Function Systems
package IFS

import (
	"math"
	"math/rand/v2"

	"github.com/tisnik/svitava-go/deepimage"
	"github.com/tisnik/svitava-go/params"
)

func invJulia(x, y, cx, cy float64) (float64, float64) {
	zx := x - cx
	zy := y - cy
	var zxn, zyn float64

	abs := math.Hypot(zx, zy)

	zxn = math.Sqrt((abs + zx) / 2)
	zyn = math.Sqrt((abs - zx) / 2)

	if zy <= 0 {
		zyn = -zyn
	}
	return zxn, zyn
}

func CalcInverseJulia(
	params params.FractalParameter,
	image deepimage.Image) {

	width := image.Resolution.Width
	height := image.Resolution.Height

	maxPoints := params.Maxiter

	x := 0.5
	y := 0.5

	for i := range maxPoints {
		xn, yn := invJulia(x, y, params.Cx0, params.Cy0)
		if rand.IntN(2) == 1 {
			xn = -xn
			yn = -yn
		}
		if i > uint(params.SettleDown) {
			xi := int(float64(width)/2 + params.Scale*xn + params.XOffset)
			yi := int(float64(height)/2 + params.Scale*yn + params.YOffset)
			if xi >= 0 && yi >= 0 && xi < int(width) && yi < int(height) {
				hits := int(image.R[yi][xi])
				if hits < params.MaxHits {
					image.R[yi][xi] += 1.0
				}
			}
		}
		x, y = xn, yn
	}
	image.RImage2IImage()
}

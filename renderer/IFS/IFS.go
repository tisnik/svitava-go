//
//  (C) Copyright 2025, 2026  Pavel Tisnovsky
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
	"math/rand/v2"

	"github.com/tisnik/svitava-go/deepimage"
	"github.com/tisnik/svitava-go/params"
)

type IfsSystem [][7]float64

func CalcIFS(
	params params.FractalParameter,
	image deepimage.Image) {

	ifs := IfsSystem{
		{0.787879, -0.424242, 0.242424, 0.859848, 1.758647, 1.408065, 0.895652},
		{-0.121212, 0.257576, 0.151515, 0.053030, -6.721654, 1.377236, 0.052174},
		{0.181818, -0.136364, 0.090909, 0.181818, 6.086107, 1.568035, 0.052174},
	}

	width := image.Resolution.Width
	height := image.Resolution.Height

	maxPoints := params.Maxiter

	// TODO: need to be part of configuration
	settleDownPoints := 10
	maxHits := 50.0

	x1 := 1.0
	y1 := 1.0

	for i := range maxPoints {
		pp := rand.Float64()
		sum := 0.0
		j := 0
		for sum <= pp {
			sum += ifs[j][6]
			j++
		}
		j--

		x2 := x1*ifs[j][0] + y1*ifs[j][1] + ifs[j][4]
		y2 := x1*ifs[j][2] + y1*ifs[j][3] + ifs[j][5]
		if i > uint(settleDownPoints) {
			xi := int(float64(width)/2 + params.Scale*x2 + params.XOffset)
			yi := int(float64(height)/2 + params.Scale*y2 + params.YOffset)
			if xi >= 0 && yi >= 0 && xi < int(width) && yi < int(height) {
				hits := float64(image.R[yi][xi])
				if hits < maxHits {
					image.R[yi][xi] += 1.0
				}
			}
		}
		x1, y1 = x2, y2
	}
	image.RImage2IImage()
}

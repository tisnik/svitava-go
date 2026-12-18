//
//  (C) Copyright 2024 - 2025  Pavel Tisnovsky
//
//  All rights reserved. This program and the accompanying materials
//  are made available under the terms of the Eclipse Public License v1.0
//  which accompanies this distribution, and is available at
//  http://www.eclipse.org/legal/epl-v10.html
//
//  Contributors:
//      Pavel Tisnovsky
//

package params

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/BurntSushi/toml"
)

// Palette describes the color palette settings used to render a fractal.
type Palette struct {
	// Name is the name of the palette.
	Name string `toml:"name"`

	// Shift offsets the palette colors.
	Shift int `toml:"shift"`

	// Slope controls the rate at which palette colors change.
	Slope int `toml:"slope"`
}

// FractalParameter structure contains information about all fractal parameters.
type FractalParameter struct {
	// Name identifies the fractal and is used as its key when parameters are loaded.
	Name string `toml:"name"`

	// Type and Class specify the fractal's type and classification.
	Type  string `toml:"type"`
	Class string `toml:"class"`

	// Cx0 and Cy0 specify the initial coordinates used by the fractal.
	Cx0 float64 `toml:"cx0"`
	Cy0 float64 `toml:"cy0"`

	// Palette specifies the colors used to render the fractal.
	Palette Palette `toml:"palette"`

	// Maxiter is the maximum number of iterations used in the calculation.
	Maxiter uint `toml:"maxiter"`

	// Bailout is the threshold used to determine when an iteration should stop.
	Bailout uint `toml:"bailout"`

	// Function1 and Function2 specify functions used in the fractal calculation.
	Function1 string `toml:"function1"`
	Function2 string `toml:"function2"`

	// Xmin, Ymin, Xmax, and Ymax define the bounds of the viewing region.
	Xmin float64 `toml:"xmin"`
	Ymin float64 `toml:"ymin"`
	Xmax float64 `toml:"xmax"`
	Ymax float64 `toml:"ymax"`

	// A, B, C, and D are additional coefficients for the fractal calculation.
	A float64 `toml:"A"`
	B float64 `toml:"B"`
	C float64 `toml:"C"`
	D float64 `toml:"D"`

	// Scale and XOffset and YOffset control the view's scale and position.
	Scale   float64 `toml:"scale"`
	XOffset float64 `toml:"x_offset"`
	YOffset float64 `toml:"y_offset"`

	// Parameters for IFS fractals and strange attractors
	SettleDown int `toml:"settle_down"`
	MaxHits    int `toml:"max_hits"`
}

// FractalParameters is a collection of fractal configurations decoded from a
// TOML file.
type FractalParameters struct {
	// Parameters contains the configurations listed under the "fractal" key.
	Parameters []FractalParameter `toml:"fractal"`
}

// LoadFractalParameters reads and decodes fractal configurations from the TOML
// file at filename. It returns the configurations in a map keyed by each
// parameter's Name. If a palette name is empty, its Slope is set to 1.
//
// The function returns an error if the file does not exist, cannot be decoded,
// or contains duplicate parameter names. For other file-stat or decode errors,
// it calls log.Fatal before returning the error.
func LoadFractalParameters(filename string) (map[string]FractalParameter, error) {
	var parameters FractalParameters
	asMap := map[string]FractalParameter{}

	_, err := os.Stat(filename)

	if os.IsNotExist(err) {
		return asMap, errors.New("Parameter file does not exist.")
	}
	if err != nil {
		log.Fatal(err)
		return asMap, err
	}

	_, err = toml.DecodeFile(filename, &parameters)
	if err != nil {
		log.Fatal(err)
		return asMap, err
	}
	for _, parameter := range parameters.Parameters {
		if _, exists := asMap[parameter.Name]; exists {
			return asMap, fmt.Errorf(
				"duplicate parameter name %q in %s",
				parameter.Name, filename)
		}
		if parameter.Palette.Name == "" {
			parameter.Palette.Slope = 1
		}
		asMap[parameter.Name] = parameter
	}
	return asMap, nil
}

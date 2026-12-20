//
//  (C) Copyright 2019, 2020, 2021, 2022, 2023, 2024  Pavel Tisnovsky
//
//  All rights reserved. This program and the accompanying materials
//  are made available under the terms of the Eclipse Public License v1.0
//  which accompanies this distribution, and is available at
//  http://www.eclipse.org/legal/epl-v10.html
//
//  Contributors:
//      Pavel Tisnovsky
//

package main

import (
	"flag"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/tisnik/svitava-go/configuration"
	"github.com/tisnik/svitava-go/image"
	_ "github.com/tisnik/svitava-go/log"
	"github.com/tisnik/svitava-go/palettes"
	"github.com/tisnik/svitava-go/renderer"
	"github.com/tisnik/svitava-go/server"

	"github.com/tisnik/svitava-go/params"
)

const (
	CONFIG_FILE_NAME = "config.toml"
)

func runInDemoMode(group string) {
	slog.Info("Starting demo mode: render all fractals available")

	bluePalette, err := palettes.LoadTextRGBPalette("data/blues.map")
	if err != nil {
		slog.Error("Unable to load palette")
		return
	}

	grayscalePalette, err := palettes.LoadTextRGBPalette("data/grayscale.map")
	if err != nil {
		slog.Error("Unable to load palette")
		return
	}

	slog.Info("Color palettes loaded")

	resolution := image.Resolution{
		Width:  512,
		Height: 512,
	}

	r := renderer.NewSingleGoroutineRenderer()

	if group != "" {
		switch group {
		case "complex":
			renderComplexFractals(r, bluePalette, resolution)
		case "IFS":
			fallthrough
		case "ifs":
			renderIFS(r, grayscalePalette, resolution)
		case "attractor":
			fallthrough
		case "attractors":
			render2DAttractors(r, grayscalePalette, resolution)
		}
	} else {
		renderComplexFractals(r, bluePalette, resolution)
		renderIFS(r, bluePalette, resolution)
		render2DAttractors(r, bluePalette, resolution)
	}

}

func renderFractal(fractal string,
	r renderer.Renderer,
	palette palettes.Palette,
	resolution image.Resolution,
	writer image.Writer,
	parameters params.FractalParameter,
	done chan string) {
	slog.Info("Rendering", fractal, "started")
	t1 := time.Now()
	img := r.RenderFractal(resolution, parameters, palette)
	writer.WriteImage(fractal+".bmp", img)
	t2 := time.Now()
	slog.Info("Rendering", "fractal", fractal, "finished in", t2.Sub(t1))
	done <- fractal
}

func render2DAttractors(r renderer.Renderer, palette palettes.Palette, resolution image.Resolution) {
	parameters, err := params.LoadFractalParameters("data/attractors.toml")
	slog.Info("Fractal configuration", "parameters", parameters, "error", err)

	var writer image.Writer
	writer = image.NewBMPImageWriter()
	slog.Info("BMP image writer initialized")

	fractals := []string{
		"Bedhead",
		"De Jong",
		"Fractal Dream",
		"Hopalong",
		"Jason Rampe 1",
		"Jason Rampe 2",
	}

	var done = make(chan string)

	for _, fractal := range fractals {
		go renderFractal(fractal, r, palette, resolution, writer, parameters[fractal], done)
	}

	for range fractals {
		fractal := <-done
		slog.Info("Rendering", "fractal", fractal, "done", "ok")
	}
}

func renderIFS(r renderer.Renderer, palette palettes.Palette, resolution image.Resolution) {
	parameters, err := params.LoadFractalParameters("data/IFS.toml")
	slog.Info("Fractal configuration", "parameters", parameters, "error", err)

	var writer image.Writer
	writer = image.NewBMPImageWriter()
	slog.Info("BMP image writer initialized")

	fractals := []string{
		"Spiral",
		"InvJulia1",
		"InvJulia2",
	}

	var done = make(chan string)

	for _, fractal := range fractals {
		go renderFractal(fractal, r, palette, resolution, writer, parameters[fractal], done)
	}

	for range fractals {
		fractal := <-done
		slog.Info("Rendering", "fractal", fractal, "done", "ok")
	}
}

func renderComplexFractals(r renderer.Renderer, palette palettes.Palette, resolution image.Resolution) {
	parameters, err := params.LoadFractalParameters("data/complex_fractals.toml")
	slog.Info("Fractal configuration", "parameters", parameters, "error", err)

	var writer image.Writer
	writer = image.NewBMPImageWriter()
	slog.Info("BMP image writer initialized")

	fractals := []string{
		"Classic Mandelbrot set",
		"Classic Julia set",
		"Mandelbrot set z=z^3+c",
		"Mandelbrot set z=z^4+c",
		"Mandelbrot set z=z^2-z+c",
		"Phoenix set, Mandelbrot variant",
		"Phoenix set, Julia variant",
		"Lambda, Mandelbrot variant",
		"Lambda, Julia variant",
		"Manowar, Mandelbrot variant",
		"Manowar, Julia variant",
		"Mandelbrot set z=z^2+z+c",
		"Mandelbrot set z=z^2-z+c",
		"Julia set z=z^2+z+c",
		"Julia set z=z^2-z+c",
	}

	var done = make(chan string)

	for _, fractal := range fractals {
		go renderFractal(fractal, r, palette, resolution, writer, parameters[fractal], done)
	}

	for range fractals {
		fractal := <-done
		slog.Info("Rendering", "fractal", fractal, "done", "ok")
	}
}

func runInServerMode(port uint) {
	slog.Info("Starting server")
	r := renderer.NewSingleGoroutineRenderer()
	server := server.NewHTTPServer(port, r)
	server.Serve()
}

func listAllFractals() {
	parameters, _ := params.LoadFractalParameters("data/complex_fractals.toml")

	names := make([]string, len(parameters))
	i := 0
	for name := range parameters {
		names[i] = name
		i++
	}
	slices.Sort(names)
	for _, name := range names {
		fmt.Println(name)
	}
}

func init() {
}

func main() {
	var width uint
	var height uint
	var aa bool
	var startServer bool
	var startTUI bool
	var execute string
	var port uint
	var demoMode bool
	var fractal string
	var listFractals bool
	var group string

	loadedConfiguration, err := configuration.LoadConfiguration(CONFIG_FILE_NAME)
	if err != nil {
		slog.Error("Unable to load configuration")
		loadedConfiguration = configuration.DefaultConfiguration()
		slog.Info("Using default configuration")
	}
	slog.Info("Configuration loaded", "configuration", loadedConfiguration)

	flag.UintVar(&width, "w", 0, "image width (shorthand)")
	flag.UintVar(&width, "width", 0, "image width")

	flag.UintVar(&height, "h", 0, "image height (shorthand)")
	flag.UintVar(&height, "height", 0, "image height")

	flag.BoolVar(&aa, "a", false, "enable antialiasing (shorthand)")
	flag.BoolVar(&aa, "antialias", false, "enable antialiasing")

	flag.BoolVar(&startTUI, "t", false, "start with text user interface (shorthand)")
	flag.BoolVar(&startTUI, "tui", false, "start with text user interface")

	flag.BoolVar(&listFractals, "l", false, "list names of all fractals that can be rendered (shorthand)")
	flag.BoolVar(&listFractals, "list", false, "list names of all fractals that can be rendered")

	flag.StringVar(&fractal, "f", "", "name of fractal to be rendered (shorthand)")
	flag.StringVar(&fractal, "fractal", "", "name of fractal to be rendered")

	flag.StringVar(&execute, "e", "", "execute given script with rendering commands (shorthand)")
	flag.StringVar(&execute, "exec", "", "execute given script with rendering commands")
	flag.StringVar(&execute, "execute", "", "execute given script with rendering commands")

	flag.BoolVar(&startServer, "s", false, "start in server mode (shorthand)")
	flag.BoolVar(&startServer, "server", false, "start in server mode")

	flag.UintVar(&port, "p", 8080, "port for the server (shorthand)")
	flag.UintVar(&port, "port", 8080, "port for the server")

	flag.BoolVar(&demoMode, "d", false, "start in demo mode (render all fractals or selected group)")
	flag.BoolVar(&demoMode, "demo", false, "start in demo mode (render all fractals or selected group")

	flag.StringVar(&group, "g", "", "group of fractals for demo mode: complex, attractors or IFS")
	flag.StringVar(&group, "group", "", "group of fractals for demo mode: complex, attractors or IFS")

	flag.Parse()

	if startServer {
		runInServerMode(port)
		return
	}

	if demoMode {
		runInDemoMode(group)
		return
	}

	if listFractals {
		listAllFractals()
		return
	}

	fmt.Println("Please choose server mode or demo mode")
}

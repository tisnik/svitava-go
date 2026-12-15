//
//  (C) Copyright 2019 - 2026  Pavel Tisnovsky
//
//  All rights reserved. This program and the accompanying materials
//  are made available under the terms of the Eclipse Public License v1.0
//  which accompanies this distribution, and is available at
//  http://www.eclipse.org/legal/epl-v10.html
//
//  Contributors:
//      Pavel Tisnovsky
//

package server

import (
	_ "embed"
	"fmt"
	"image/png"
	"log/slog"
	"net/http"
	"os"

	"github.com/tisnik/svitava-go/image"
	"github.com/tisnik/svitava-go/palettes"
	"github.com/tisnik/svitava-go/params"
	"github.com/tisnik/svitava-go/renderer"
)

const ParameterFileName = "data/svitava.toml"

// Server interface can be satisfied by any structure that implements Serve()
// method
type Server interface {
	Serve()
}

// HTTPServer structure that satisfy Server interface
type HTTPServer struct {
	port     uint
	renderer renderer.Renderer
}

// NewHTTPServer constructs new instance of HTTP server
func NewHTTPServer(port uint, renderer renderer.Renderer) Server {
	return HTTPServer{
		port:     port,
		renderer: renderer,
	}
}

func (s HTTPServer) galleryPageHandler(w http.ResponseWriter, r *http.Request) {
}

func (s HTTPServer) settingsPageHandler(w http.ResponseWriter, r *http.Request) {
}

func (s HTTPServer) mandelbrotPageHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web-content/mandelbrot.html")
}

func (s HTTPServer) complexFractalsPageHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web-content/complex.html")
}

func (s HTTPServer) attractorsFractalsPageHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web-content/attractors.html")
}

func (s HTTPServer) fractalImageHandler(w http.ResponseWriter, r *http.Request) {
	fractalName, err := parseStringQueryParameter(r, "fractal", "Classic Mandelbrot set")
	if err != nil {
		http.Error(w, "invalid 'fractal' parameter provided", http.StatusBadRequest)
		return
	}

	paletteName, err := parseStringQueryParameter(r, "palette", "mandmap")
	if err != nil {
		http.Error(w, "invalid 'palette' parameter provided", http.StatusBadRequest)
		return
	}

	width, err := parseUintQueryParameter(r, "width", 128)
	if err != nil {
		http.Error(w, "invalid 'width' parameter provided", http.StatusBadRequest)
		return
	}

	height, err := parseUintQueryParameter(r, "height", 128)
	if err != nil {
		http.Error(w, "invalid 'height' parameter provided", http.StatusBadRequest)
		return
	}

	resolution := image.Resolution{
		Width:  uint(width),
		Height: uint(height),
	}
	slog.Info("Fractal to be rendered", "name", fractalName, "palette", paletteName, "resolution", resolution)
	palette, _ := palettes.LoadTextRGBPalette("data/" + paletteName + ".map")
	parametersMap, _ := params.LoadFractalParameters(ParameterFileName)

	if parameters, found := parametersMap[fractalName]; found {
		img := s.renderer.RenderFractal(resolution, parameters, palette)
		png.Encode(w, img)
		return
	}
	http.Error(w, "fractal now found", http.StatusBadRequest)
}

// Serve method starts HTTP server that provides all static and dynamic data
func (s HTTPServer) Serve() {
	slog.Info("Starting server", "port", s.port)
	/* http.Handle("/", http.FileServer(http.Dir("web-content/"))) */

	http.HandleFunc("/", s.IndexPageHandler)
	http.HandleFunc("/main-menu", s.MainMenuHandler)
	http.HandleFunc("/new-fractal", s.NewFractalHandler)
	http.HandleFunc("/gallery", s.galleryPageHandler)
	http.HandleFunc("/settings", s.settingsPageHandler)
	http.HandleFunc("/svitava.css", s.StyleSheetHandler)
	http.HandleFunc("/icons/{name}", s.StaticIconHandler)
	http.HandleFunc("/scripts/{name}", s.ScriptsHandler)
	http.HandleFunc("/image/new_fractal/{path}", s.StaticImageHandler)
	http.HandleFunc("/fractal-group/mandelbrot", s.GroupMandelbrotPageHander)
	http.HandleFunc("/fractal-group/complex", s.complexFractalsPageHandler)
	//http.HandleFunc("/fractal-group/noise", s.complexFractalsPageHandler)
	http.HandleFunc("/fractal-group/attractors", s.attractorsFractalsPageHandler)
	//http.HandleFunc("/fractal-group/ifs", s.complexFractalsPageHandler)

	//http.HandleFunc("/image/main/{type}", s.staticImageHandler)
	http.HandleFunc("/render", s.fractalImageHandler)

	// int port -> address
	addr := fmt.Sprintf(":%d", s.port)
	err := http.ListenAndServe(addr, nil)
	if err != nil {
		slog.Error("Unable to listen+serve", "error", err)
		os.Exit(1)
	}
}

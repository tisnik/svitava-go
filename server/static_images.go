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
	"embed"
	"log"
	"net/http"
	"strings"
)

// ---------------------------------------------------------------------------
// Resources embedded into the final binary file
// ---------------------------------------------------------------------------

// Static images in PNG format
//
//go:embed images/*.png
var StaticImages embed.FS

// StaticImage serves a PNG and JPEG images from the embedded static image bundle.
//
// It maps requests under /images/ to files in the images/ directory, reads the
// requested file from StaticImages, and writes it to the response with a
// Content-Type of image/png.
//
// If the icon cannot be found or read, it logs the error and returns a 404
// Not Found.
func (s HTTPServer) StaticImageHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.String()

	// construct proper image name from provided path
	imageName := "images/" + strings.TrimPrefix(path, "/images/")

	// read text data bundled together with the application
	textData, err := StaticImages.ReadFile(imageName)
	if err != nil {
		log.Print(err)
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(textData)
}

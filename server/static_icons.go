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

// Static icons in SVG format
//
//go:embed icons/*.svg
var StaticIcons embed.FS

// StaticIconHandler serves a SVG icon from the embedded static icon bundle.
//
// It maps requests under /icons/ to files in the icons/ directory, reads the
// requested file from StaticIcons, and writes it to the response with a
// Content-Type of image/svg+xml.
//
// If the icon cannot be found or read, it logs the error and returns a 404
// Not Found.
func (s HTTPServer) StaticIconHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.String()

	// construct proper image name from provided path
	imageName := "icons/" + strings.TrimPrefix(path, "/icons/")

	// read text data bundled together with the application
	textData, err := StaticIcons.ReadFile(imageName)
	if err != nil {
		log.Print(err)
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Write(textData)
}

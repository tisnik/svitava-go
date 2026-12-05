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

// Scripts
//
//go:embed scripts/*.js
var Scripts embed.FS

// scriptsHandler serves a JavaScript scripts from the embedded static bundle.
//
// It maps requests under /scripts/ to files in the scripts/ directory, reads the
// requested file from Scripts, and writes it to the response with a
// Content-Type of text/javascript.
//
// If the icon cannot be found or read, it logs the error and returns a 404
// Not Found.
func (s HTTPServer) ScriptsHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.String()

	// construct proper image name from provided path
	imageName := "scripts/" + strings.TrimPrefix(path, "/scripts/")

	// read text data bundled together with the application
	textData, err := Scripts.ReadFile(imageName)
	if err != nil {
		log.Print(err)
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/javascript")
	w.Write(textData)
}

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
	"io"
	"net/http"
)

// ---------------------------------------------------------------------------
// Resources embedded into the final binary file
// ---------------------------------------------------------------------------

// HTML pages, templates, and part of pages
//
//go:embed group_mandelbrot.html
var MandelbrotPage string

func (s HTTPServer) GroupMandelbrotPageHander(writer http.ResponseWriter, r *http.Request) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(writer, MandelbrotPage)
}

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

package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tisnik/svitava-go/server"
)

func TestIndexPageHandler(t *testing.T) {
	// Create a new dummy HTTPServer instance
	srv := server.HTTPServer{}

	// Create a request to the handler
	request, _ := http.NewRequest("GET", "localhost:8080/", nil)
	request.Header.Set("Accept", "text/html")

	// Create a response recorder
	recorder := httptest.NewRecorder()

	// Call the handler
	srv.IndexPageHandler(recorder, request)

	// Check the status code
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, recorder.Code)
	}

	// Check the content type header
	expectedContentType := "text/html; charset=utf-8"
	actualContentType := recorder.Header().Get("Content-Type")
	if actualContentType != expectedContentType {
		t.Errorf("Expected Content-Type %s, got %s", expectedContentType, actualContentType)
	}

	// Check the response body matches indexPage
	expectedBody := server.IndexPage
	actualBody := recorder.Body.String()
	if actualBody != expectedBody {
		t.Errorf("Expected body %q, got %q", expectedBody, actualBody)
	}
}

//
//  (C) Copyright 2024, 2026  Pavel Tisnovsky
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
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScriptsHandler(t *testing.T) {
	// Create a new dummy HTTPServer instance
	srv := HTTPServer{}

	// Create a request to the handler
	request, _ := http.NewRequest("GET", "/scripts/svitava.js", nil)
	request.Header.Set("Accept", "application/javascript")

	// Create a response recorder
	recorder := httptest.NewRecorder()

	// Call the handler
	srv.scriptsHandler(recorder, request)

	// Check the status code
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, recorder.Code)
	}

	// Check the content type header
	expectedContentType := "application/javascript"
	actualContentType := recorder.Header().Get("Content-Type")
	if actualContentType != expectedContentType {
		t.Errorf("Expected Content-Type %s, got %s", expectedContentType, actualContentType)
	}

	// Check the response body
	expectedBody, err := Scripts.ReadFile("scripts/svitava.js")
	if err != nil {
		t.Fatal(err)
		return
	}
	actualBody := recorder.Body.String()
	if actualBody != string(expectedBody) {
		t.Errorf("Expected body %q, got %q", expectedBody, actualBody)
	}
}

func TestInvalidScriptPath(t *testing.T) {
	oldOutput := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(oldOutput)

	// Create a new dummy HTTPServer instance
	srv := HTTPServer{}

	// Create a request to the handler
	request, _ := http.NewRequest("GET", "/scripts/unknown.js", nil)
	request.Header.Set("Accept", "application/javascript")

	// Create a response recorder
	recorder := httptest.NewRecorder()

	// Call the handler
	srv.scriptsHandler(recorder, request)

	// Check status code
	if recorder.Code != http.StatusNotFound {
		t.Errorf("Expected 404 Not Found, got %d", recorder.Code)
	}
}

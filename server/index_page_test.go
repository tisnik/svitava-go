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
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIndexPageHandler(t *testing.T) {
	// Create a dummy HTTPServer instance
	s := &HTTPServer{}

	// Create a request and response recorder
	req, _ := http.NewRequest("GET", "localhost:8080/", nil)
	recorder := httptest.NewRecorder()

	// Call the handler
	s.indexPageHandler(recorder, req)

	// Check the status code
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, recorder.Code)
	}

	// Check Content-Type header
	expectedContentType := "text/html; charset=utf-8"
	actualContentType := recorder.Header().Get("Content-Type")
	if actualContentType != expectedContentType {
		t.Errorf("Expected Content-Type %q, got %q", expectedContentType, actualContentType)
	}

	// Check the response body matches indexPage
	expectedBody := indexPage
	actualBody := recorder.Body.String()
	if actualBody != expectedBody {
		t.Errorf("Expected body %q, got %q", expectedBody, actualBody)
	}
}

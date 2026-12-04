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

func TestStyleSheetHandler(t *testing.T) {
	// Create a new dummy HTTPServer instance
	srv := server.HTTPServer{}

	// Create a request to the handler
	request, _ := http.NewRequest("GET", "/svitava.css", nil)
	request.Header.Set("Accept", "text/css")

	// Create a response recorder
	recorder := httptest.NewRecorder()

	// Call the handler
	srv.StyleSheetHandler(recorder, request)

	// Check the status code
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, recorder.Code)
	}

	// Check the content type header
	expectedContentType := "text/css; charset=utf-8"
	actualContentType := recorder.Header().Get("Content-Type")
	if actualContentType != expectedContentType {
		t.Errorf("Expected Content-Type %q, got %q", expectedContentType, actualContentType)
	}

	// Check the response body matches stylesheet
	expectedBody := server.SvitavaStylesheet
	actualBody := recorder.Body.String()
	if actualBody != expectedBody {
		t.Errorf("Expected body %q, got %q", expectedBody, actualBody)
	}
}

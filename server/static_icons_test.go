package server

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStaticIconHandler(t *testing.T) {
	// Create a new HTTPServer instance
	srv := HTTPServer{}

	// Create a request to the handler
	req, _ := http.NewRequest("GET", "/icons/new.svg", nil)
	req.Header.Set("Accept", "text/css")

	// Create a response recorder
	recorder := httptest.NewRecorder()

	// Call the handler
	srv.staticIconHandler(recorder, req)

	// Check status code
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", recorder.Code)
	}

	// Check content type
	expectedContentType := "image/svg+xml"
	if recorder.Header().Get("Content-Type") != expectedContentType {
		t.Errorf("Expected Content-Type %s, got %s", expectedContentType, recorder.Header().Get("Content-Type"))
	}

	// Check the response body
	expectedBody, err := StaticIcons.ReadFile("icons/new.svg")
	if err != nil {
		t.Fatal(err)
		return
	}
	actualBody := recorder.Body.String()
	if actualBody != string(expectedBody) {
		t.Errorf("Expected body %q, got %q", expectedBody, actualBody)
	}
}

func TestInvalidIconPath(t *testing.T) {
	oldOutput := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(oldOutput)

	// Create a new HTTPServer instance
	srv := HTTPServer{}

	// Create a request to the handler
	req, _ := http.NewRequest("GET", "/icons/invalid.svg", nil)
	req.Header.Set("Accept", "text/css")

	// Create a response recorder
	recorder := httptest.NewRecorder()

	// Call the handler
	srv.staticIconHandler(recorder, req)

	// Check status code
	if recorder.Code != http.StatusNotFound {
		t.Errorf("Expected 404 Not Found, got %d", recorder.Code)
	}

}

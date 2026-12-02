// Copyright (c) 2026 Your Name. All rights reserved.
package server

import (
	"fmt"
	"net/http"
	"testing"
)

func TestParseStringQueryParameter(t *testing.T) {
	tests := []struct {
		rawQuery     string
		parameter    string
		defaultValue string
		expected     string
		err          error
	}{
		// Test case 1: parameter present with value
		{rawQuery: "param=value", parameter: "param", defaultValue: "default", expected: "value", err: nil},
		// Test case 2: parameter missing, use default
		{rawQuery: "other=abc", parameter: "missing", defaultValue: "default", expected: "default", err: nil},
		// Test case 3: parameter with multiple values (only first should be used)
		{rawQuery: "param=val1&param=val2", parameter: "param", defaultValue: "default", expected: "val1", err: nil},
		// Test case 4: error parsing query
		{rawQuery: "invalid%%query", parameter: "param", defaultValue: "default", expected: "default", err: fmt.Errorf("invalid character '#'")},
	}

	for _, tt := range tests {
		r, _ := http.NewRequest("GET", "http://example.com?"+tt.rawQuery, nil)
		result, err := parseStringQueryParameter(r, tt.parameter, tt.defaultValue)

		if result != tt.expected {
			t.Errorf("Test case %v: expected %q, got %q", tt, tt.expected, result)
		}
		if err != nil && tt.err == nil {
			t.Errorf("Test case %v: unexpected error: %v", tt, err)
		} else if err == nil && tt.err != nil {
			t.Errorf("Test case %v: expected error %v, got none", tt, tt.err)
		}
	}
}

func TestParseUintQueryParameter(t *testing.T) {
	tests := []struct {
		rawQuery     string
		parameter    string
		defaultValue uint
		expected     uint
		err          error
	}{
		// Test case 1: valid numeric parameter
		{rawQuery: "id=42", parameter: "id", defaultValue: 0, expected: 42, err: nil},
		// Test case 2: parameter missing, use default
		{rawQuery: "other=abc", parameter: "missing", defaultValue: 100, expected: 100, err: nil},
		// Test case 3: non-numeric value
		{rawQuery: "id=abc", parameter: "id", defaultValue: 0, expected: 0, err: fmt.Errorf("invalid syntax")},
		// Test case 4: overflow (value exceeds uint max)
		{rawQuery: "id=18446744073709551616", parameter: "id", defaultValue: 0, expected: 0, err: fmt.Errorf("value out of range")},
	}

	for _, tt := range tests {
		r, _ := http.NewRequest("GET", "http://example.com?"+tt.rawQuery, nil)
		result, err := parseUintQueryParameter(r, tt.parameter, tt.defaultValue)

		if result != tt.expected {
			t.Errorf("Test case %v: expected %d, got %d", tt, tt.expected, result)
		}
		if err != nil && tt.err == nil {
			t.Errorf("Test case %v: unexpected error: %v", tt, err)
		} else if err == nil && tt.err != nil {
			t.Errorf("Test case %v: expected error %v, got none", tt, tt.err)
		}
	}
}

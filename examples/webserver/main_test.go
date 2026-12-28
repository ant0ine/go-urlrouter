package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebserver(t *testing.T) {
	handler := newHandler()
	for _, tc := range []struct {
		path string
		code int
		body string
	}{
		{"/", http.StatusNotFound, "404 page not found\n"},
		{"/favicon.ico", http.StatusNotFound, "404 page not found\n"},
		{"/hello/Ada", http.StatusOK, "Hello Ada"},
		{"/bonjour/Ada", http.StatusOK, "Bonjour Ada"},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.code || w.Body.String() != tc.body {
			t.Errorf("%s: got (%d, %q), want (%d, %q)", tc.path, w.Code, w.Body.String(), tc.code, tc.body)
		}
	}
}

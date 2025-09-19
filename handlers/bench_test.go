package handlers

import (
	"net/http/httptest"
	"testing"
)

func BenchmarkAddHandler(b *testing.B) {
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/add?a=5&b=3", nil)
		rr := httptest.NewRecorder()
		AddHandler(rr, req)
	}
}

func BenchmarkAddHandlerInvalidInput(b *testing.B) {
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/add?a=invalid&b=3", nil)
		rr := httptest.NewRecorder()
		AddHandler(rr, req)
	}
}

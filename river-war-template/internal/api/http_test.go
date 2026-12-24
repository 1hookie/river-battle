package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Код и message доходят до вызывающего: §4.5 требует напечатать message целиком.
func TestPostJSONReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"unknown userToken"}`))
	}))
	defer srv.Close()

	_, err := PostJSON[StateRequest, StateResponse](&http.Client{}, srv.URL, StateRequest{})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T: %v", err, err)
	}
	if apiErr.Code != http.StatusNotFound {
		t.Errorf("code = %d, want %d", apiErr.Code, http.StatusNotFound)
	}
	if apiErr.Message != "unknown userToken" {
		t.Errorf("message = %q, want %q", apiErr.Message, "unknown userToken")
	}
}

func TestPostJSONSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"gameToken":"abc"}`))
	}))
	defer srv.Close()

	answer, err := PostJSON[HelloRequest, HelloResponse](&http.Client{}, srv.URL, HelloRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if answer.GameToken != "abc" {
		t.Errorf("gameToken = %q, want %q", answer.GameToken, "abc")
	}
}

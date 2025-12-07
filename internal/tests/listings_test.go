package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAllListings(t *testing.T) {
	router := TestRouter()

	req, _ := http.NewRequest("GET", "/listings", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.Code)
	}
}

func TestGetListingByID(t *testing.T) {
	router := TestRouter()

	req, _ := http.NewRequest("GET", "/listings/1", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != 200 {
		t.Fatalf("expected 200 OK, got %d", resp.Code)
	}
}

func TestGetListingsByCategory(t *testing.T) {
	router := TestRouter()

	req, _ := http.NewRequest("GET", "/listings/category/furniture", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != 200 {
		t.Fatalf("expected 200 OK, got %d", resp.Code)
	}

	var data []map[string]interface{}
	json.Unmarshal(resp.Body.Bytes(), &data)

	if len(data) == 0 {
		t.Fatalf("expected listings for furniture, got 0")
	}
}

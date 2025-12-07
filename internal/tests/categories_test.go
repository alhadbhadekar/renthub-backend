package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetCategories(t *testing.T) {
	router := TestRouter()

	req, _ := http.NewRequest("GET", "/categories", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.Code)
	}

	var data []map[string]interface{}
	if err := json.Unmarshal(resp.Body.Bytes(), &data); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if len(data) == 0 {
		t.Fatalf("expected categories, got 0")
	}
}

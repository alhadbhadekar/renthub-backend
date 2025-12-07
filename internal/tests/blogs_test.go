package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAllBlogs(t *testing.T) {
	router := TestRouter()

	req, _ := http.NewRequest("GET", "/blogs", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != 200 {
		t.Fatalf("expected 200 OK, got %d", resp.Code)
	}
}

func TestCreateBlog(t *testing.T) {
	router := TestRouter()

	body := bytes.NewBuffer([]byte(`{
		"title": "New Blog",
		"description": "Desc",
		"slug": "new-blog",
		"date": "2025-01-01",
		"image": "img.png",
		"content": "Hello"
	}`))

	req, _ := http.NewRequest("POST", "/admin/blogs", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Admin-Token", "dev-secret")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", w.Code)
	}
}

func TestDeleteBlog(t *testing.T) {
	router := TestRouter()

	// Assume ID 1 exists in memory
	req, _ := http.NewRequest("DELETE", "/admin/blogs/1", nil)
	req.Header.Set("X-Admin-Token", "dev-secret")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", w.Code)
	}
}

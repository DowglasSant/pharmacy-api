package router_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dowglassant/pharmacy-api/internal/handler"
	"github.com/dowglassant/pharmacy-api/internal/model"
	"github.com/dowglassant/pharmacy-api/internal/router"
)

type mockService struct{}

func (m *mockService) Create(med *model.Medicine) error       { return nil }
func (m *mockService) List() ([]model.Medicine, error)        { return []model.Medicine{}, nil }

func newRouter() http.Handler {
	h := handler.New(&mockService{})
	health := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
	return router.New(h, health)
}

func TestHealthRoute(t *testing.T) {
	r := newRouter()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestMedicinesRoute_Registered(t *testing.T) {
	r := newRouter()
	req := httptest.NewRequest(http.MethodGet, "/medicines", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code == http.StatusNotFound {
		t.Error("/medicines not registered")
	}
}

func TestUnknownRoute_Returns404(t *testing.T) {
	r := newRouter()
	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dowglassant/pharmacy-api/internal/handler"
	"github.com/dowglassant/pharmacy-api/internal/model"
)

type mockService struct {
	createFn func(m *model.Medicine) error
	listFn   func() ([]model.Medicine, error)
}

func (m *mockService) Create(med *model.Medicine) error {
	if m.createFn != nil {
		return m.createFn(med)
	}
	return nil
}

func (m *mockService) List() ([]model.Medicine, error) {
	if m.listFn != nil {
		return m.listFn()
	}
	return []model.Medicine{}, nil
}

func do(h *handler.Handler, method, body string) *httptest.ResponseRecorder {
	var b *bytes.Buffer
	if body != "" {
		b = bytes.NewBufferString(body)
	} else {
		b = &bytes.Buffer{}
	}
	req := httptest.NewRequest(method, "/medicines", b)
	w := httptest.NewRecorder()
	h.Medicines(w, req)
	return w
}

func TestPost_Success(t *testing.T) {
	h := handler.New(&mockService{
		createFn: func(m *model.Medicine) error { m.ID = 42; return nil },
	})
	w := do(h, http.MethodPost, `{"name":"Aspirin","batch":"B001","quantity":50}`)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}
	var m model.Medicine
	json.NewDecoder(w.Body).Decode(&m)
	if m.ID != 42 {
		t.Errorf("expected ID=42, got %d", m.ID)
	}
}

func TestPost_InvalidJSON(t *testing.T) {
	w := do(handler.New(&mockService{}), http.MethodPost, `{bad`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestPost_MissingName(t *testing.T) {
	w := do(handler.New(&mockService{}), http.MethodPost, `{"batch":"B001"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestPost_MissingBatch(t *testing.T) {
	w := do(handler.New(&mockService{}), http.MethodPost, `{"name":"Aspirin"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestPost_ServiceError(t *testing.T) {
	h := handler.New(&mockService{
		createFn: func(m *model.Medicine) error { return errors.New("db error") },
	})
	w := do(h, http.MethodPost, `{"name":"Aspirin","batch":"B001"}`)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGet_Success(t *testing.T) {
	h := handler.New(&mockService{
		listFn: func() ([]model.Medicine, error) {
			return []model.Medicine{{ID: 1, Name: "Aspirin", Batch: "B001", Quantity: 10}}, nil
		},
	})
	w := do(h, http.MethodGet, "")

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var medicines []model.Medicine
	json.NewDecoder(w.Body).Decode(&medicines)
	if len(medicines) != 1 {
		t.Errorf("expected 1 medicine, got %d", len(medicines))
	}
}

func TestGet_ServiceError(t *testing.T) {
	h := handler.New(&mockService{
		listFn: func() ([]model.Medicine, error) { return nil, errors.New("db error") },
	})
	w := do(h, http.MethodGet, "")
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestMedicines_MethodNotAllowed(t *testing.T) {
	w := do(handler.New(&mockService{}), http.MethodDelete, "")
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}

func TestPost_ResponseContentType(t *testing.T) {
	h := handler.New(&mockService{
		createFn: func(m *model.Medicine) error { m.ID = 1; return nil },
	})
	w := do(h, http.MethodPost, `{"name":"A","batch":"B"}`)
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected application/json, got %s", ct)
	}
}

func TestGet_EmptyList(t *testing.T) {
	h := handler.New(&mockService{
		listFn: func() ([]model.Medicine, error) { return []model.Medicine{}, nil },
	})
	w := do(h, http.MethodGet, "")

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var medicines []model.Medicine
	json.NewDecoder(w.Body).Decode(&medicines)
	if len(medicines) != 0 {
		t.Errorf("expected empty list, got %d items", len(medicines))
	}
}

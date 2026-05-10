package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/dowglassant/pharmacy-api/internal/model"
)

type Service interface {
	Create(m *model.Medicine) error
	List() ([]model.Medicine, error)
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Medicines(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		h.createMedicine(w, r)
	case http.MethodGet:
		h.listMedicines(w, r)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) createMedicine(w http.ResponseWriter, r *http.Request) {
	var m model.Medicine
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if m.Name == "" || m.Batch == "" {
		writeError(w, "name and batch are required", http.StatusBadRequest)
		return
	}

	if err := h.svc.Create(&m); err != nil {
		log.Printf("erro ao criar medicine: %v", err)
		writeError(w, "failed to create medicine", http.StatusInternalServerError)
		return
	}

	log.Printf("medicine created: id=%d name=%s batch=%s qty=%d", m.ID, m.Name, m.Batch, m.Quantity)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(m)
}

func (h *Handler) listMedicines(w http.ResponseWriter, r *http.Request) {
	medicines, err := h.svc.List()
	if err != nil {
		log.Printf("erro ao listar medicines: %v", err)
		writeError(w, "failed to list medicines", http.StatusInternalServerError)
		return
	}

	log.Printf("medicines listed (%d records)", len(medicines))
	json.NewEncoder(w).Encode(medicines)
}

func writeError(w http.ResponseWriter, message string, status int) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"message": message})
}

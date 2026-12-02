package handler

import (
	"calc/src/model"
	"calc/src/repository"
	"calc/src/service"
	"encoding/json"
	"net/http"
)

type PemakaianHandler struct {
	repo    *repository.PemakaianRepo
	service *service.PemakaianService
}

func NewPemakaianHandler(repo *repository.PemakaianRepo, svc *service.PemakaianService) *PemakaianHandler {
	return &PemakaianHandler{repo: repo, service: svc}
}

func (h *PemakaianHandler) GetAllPemakaian(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetPemakaian(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (h *PemakaianHandler) CreatePemakaian(w http.ResponseWriter, r *http.Request) {
	var input model.Pemakaian

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON Format", http.StatusBadRequest)
		return
	}

	createdPemakaian, err := h.service.Create(r.Context(), input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdPemakaian)

}

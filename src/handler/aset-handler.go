package handler

import (
	"calc/src/model"
	"calc/src/repository"
	"calc/src/service"
	"encoding/json"
	"net/http"
)

type AsetHandler struct {
	repo    *repository.AsetRepo
	service *service.AsetService
}

func NewAsetHandler(repo *repository.AsetRepo, svc *service.AsetService) *AsetHandler {
	return &AsetHandler{repo: repo, service: svc}
}

func (h *AsetHandler) GetAllAset(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetAset(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (h *AsetHandler) CreateAset(w http.ResponseWriter, r *http.Request) {
	var input model.Aset
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON Format", http.StatusBadRequest)
		return
	}

	createdAset, err := h.service.Create(r.Context(), input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdAset)
}

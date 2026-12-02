package handler

import (
	"calc/src/model"
	"calc/src/repository"
	"calc/src/service"
	"encoding/json"
	"net/http"
)

type KategoriHandler struct {
	repo    *repository.KategoriRepo
	service *service.KategoriService
}

func NewKategoriHandler(repo *repository.KategoriRepo, svc *service.KategoriService) *KategoriHandler {
	return &KategoriHandler{repo: repo, service: svc}
}

func (h *KategoriHandler) GetAllKategori(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetKategori(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (h *KategoriHandler) CreateKategori(w http.ResponseWriter, r *http.Request) {
	var input model.Kategori
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON Format", http.StatusBadRequest)
		return
	}

	createdKategori, err := h.service.Create(r.Context(), input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdKategori)
}

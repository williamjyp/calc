package service

import (
	"calc/src/model"
	"calc/src/repository"
	"context"
	"errors"
	"fmt"
	"strings"
)

type KategoriService struct {
	repo *repository.KategoriRepo
}

func NewKategoriService(repo *repository.KategoriRepo) *KategoriService {
	return &KategoriService{repo: repo}
}

func (s *KategoriService) Create(ctx context.Context, input model.Kategori) (model.Kategori, error) {
	input.KodeKategori = strings.TrimSpace(input.KodeKategori)
	input.NamaKategori = strings.TrimSpace(input.NamaKategori)

	if input.KodeKategori == "" {
		return model.Kategori{}, errors.New("Kode Kategori is required")
	}
	if input.NamaKategori == "" {
		return model.Kategori{}, errors.New("Nama Kategori is required")
	}

	created, err := s.repo.CreateKategori(ctx, input)
	if err != nil {
		return model.Kategori{}, fmt.Errorf("Error insert failed: %w", err)
	}

	return created, nil
}

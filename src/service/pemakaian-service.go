package service

import (
	"calc/src/model"
	"calc/src/repository"
	"context"
	"errors"
	"fmt"
	"strings"
)

type PemakaianService struct {
	repo *repository.PemakaianRepo
}

func NewPemakaianService(repo *repository.PemakaianRepo) *PemakaianService {
	return &PemakaianService{repo: repo}
}

func (s *PemakaianService) Create(ctx context.Context, input model.Pemakaian) (model.Pemakaian, error) {
	input.DipakaiOleh = strings.TrimSpace(input.DipakaiOleh)

	if input.DipakaiOleh == "" {
		return model.Pemakaian{}, errors.New("Kode Kategori is required")
	}

	created, err := s.repo.CreatePemakaian(ctx, input)
	if err != nil {
		return model.Pemakaian{}, fmt.Errorf("Error insert failed: %w", err)
	}

	return created, nil
}

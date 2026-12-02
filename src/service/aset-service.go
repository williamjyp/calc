package service

import (
	"calc/src/model"
	"calc/src/repository"
	"context"
	"errors"
	"fmt"
	"strings"
)

type AsetService struct {
	repo *repository.AsetRepo
}

func NewAsetService(repo *repository.AsetRepo) *AsetService {
	return &AsetService{repo: repo}
}

func (s *AsetService) Create(ctx context.Context, input model.Aset) (model.Aset, error) {
	input.KodeAset = strings.TrimSpace(input.KodeAset)
	input.NamaAset = strings.TrimSpace(input.NamaAset)

	if input.KodeAset == "" {
		return model.Aset{}, errors.New("Kode Aset is required")
	}
	if input.NamaAset == "" {
		return model.Aset{}, errors.New("Nama Aset is required")
	}
	if input.Jumlah < 0 {
		return model.Aset{}, errors.New("Jumlah should be more than 0")
	}

	created, err := s.repo.CreateAset(ctx, input)
	if err != nil {
		return model.Aset{}, fmt.Errorf("Error insert failed: %w", err)
	}

	return created, nil
}

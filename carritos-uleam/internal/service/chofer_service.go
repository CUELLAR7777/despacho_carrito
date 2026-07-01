package service

import (
	"errors"

	"uleam-transporte/internal/dominio"
	"uleam-transporte/internal/storage"
)

type ChoferService struct {
	repo dominio.ChoferRepository
}

func NewChoferService(repo dominio.ChoferRepository) *ChoferService {
	return &ChoferService{repo: repo}
}

func (s *ChoferService) CrearChofer(chofer dominio.Chofer) (dominio.Chofer, error) {
	if err := chofer.Validate(); err != nil {
		return chofer, err
	}

	existing, err := s.repo.GetChoferByLicencia(chofer.Licencia)
	if err == nil {
		return existing, errors.New("ya existe un chofer con la licencia " + chofer.Licencia)
	}
	if !errors.Is(err, storage.ErrNotFound) {
		return chofer, err
	}

	return s.repo.CreateChofer(chofer)
}

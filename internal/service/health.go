package service

import "go-layered-template/internal/repository"

type HealthService interface {
	Check() error
}

type healthServiceImpl struct {
	healthRepo repository.HealthRepository
}

func NewHealthService(healthRepo repository.HealthRepository) HealthService {
	return &healthServiceImpl{
		healthRepo: healthRepo,
	}
}

func (s *healthServiceImpl) Check() error {
	return s.healthRepo.Check()
}

package service

import "github.com/dowglassant/pharmacy-api/internal/model"

type Repository interface {
	Save(m *model.Medicine) error
	FindAll() ([]model.Medicine, error)
}

type MedicineService struct {
	repo Repository
}

func NewMedicineService(repo Repository) *MedicineService {
	return &MedicineService{repo: repo}
}

func (s *MedicineService) Create(m *model.Medicine) error {
	return s.repo.Save(m)
}

func (s *MedicineService) List() ([]model.Medicine, error) {
	return s.repo.FindAll()
}

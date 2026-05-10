package service_test

import (
	"errors"
	"testing"

	"github.com/dowglassant/pharmacy-api/internal/model"
	"github.com/dowglassant/pharmacy-api/internal/service"
)

type mockRepo struct {
	saveFn    func(m *model.Medicine) error
	findAllFn func() ([]model.Medicine, error)
}

func (m *mockRepo) Save(med *model.Medicine) error {
	return m.saveFn(med)
}

func (m *mockRepo) FindAll() ([]model.Medicine, error) {
	return m.findAllFn()
}

func TestCreate_Success(t *testing.T) {
	repo := &mockRepo{
		saveFn: func(m *model.Medicine) error {
			m.ID = 1
			return nil
		},
	}
	svc := service.NewMedicineService(repo)
	m := &model.Medicine{Name: "Aspirin", Batch: "B001", Quantity: 100}

	if err := svc.Create(m); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if m.ID != 1 {
		t.Errorf("expected ID=1, got %d", m.ID)
	}
}

func TestCreate_RepositoryError(t *testing.T) {
	repo := &mockRepo{
		saveFn: func(m *model.Medicine) error {
			return errors.New("db error")
		},
	}
	svc := service.NewMedicineService(repo)

	if err := svc.Create(&model.Medicine{Name: "X", Batch: "Y"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestList_Success(t *testing.T) {
	expected := []model.Medicine{{ID: 1, Name: "Aspirin", Batch: "B001", Quantity: 10}}
	repo := &mockRepo{
		findAllFn: func() ([]model.Medicine, error) { return expected, nil },
	}
	svc := service.NewMedicineService(repo)

	result, err := svc.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(result) != 1 || result[0].ID != 1 {
		t.Errorf("unexpected result: %v", result)
	}
}

func TestList_RepositoryError(t *testing.T) {
	repo := &mockRepo{
		findAllFn: func() ([]model.Medicine, error) {
			return nil, errors.New("db error")
		},
	}
	svc := service.NewMedicineService(repo)

	if _, err := svc.List(); err == nil {
		t.Fatal("expected error, got nil")
	}
}

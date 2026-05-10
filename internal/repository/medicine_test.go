package repository_test

import (
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/dowglassant/pharmacy-api/internal/model"
	"github.com/dowglassant/pharmacy-api/internal/repository"
)

func TestSave_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO medicines`).
		WithArgs("Aspirin", "B001", 100).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	repo := repository.NewMedicineRepository(db)
	m := &model.Medicine{Name: "Aspirin", Batch: "B001", Quantity: 100}

	if err := repo.Save(m); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if m.ID != 1 {
		t.Errorf("expected ID=1, got %d", m.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestSave_DBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO medicines`).
		WithArgs("Aspirin", "B001", 0).
		WillReturnError(errors.New("unique violation"))

	repo := repository.NewMedicineRepository(db)
	m := &model.Medicine{Name: "Aspirin", Batch: "B001"}

	if err := repo.Save(m); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestFindAll_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "name", "batch", "quantity"}).
		AddRow(1, "Aspirin", "B001", 10).
		AddRow(2, "Paracetamol", "B002", 20)

	mock.ExpectQuery(`SELECT id, name, batch, quantity FROM medicines`).
		WillReturnRows(rows)

	repo := repository.NewMedicineRepository(db)
	medicines, err := repo.FindAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(medicines) != 2 {
		t.Errorf("expected 2, got %d", len(medicines))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestFindAll_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT id, name, batch, quantity FROM medicines`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "batch", "quantity"}))

	repo := repository.NewMedicineRepository(db)
	medicines, err := repo.FindAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(medicines) != 0 {
		t.Errorf("expected empty slice, got %d", len(medicines))
	}
}

func TestFindAll_DBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT id, name, batch, quantity FROM medicines`).
		WillReturnError(errors.New("connection lost"))

	repo := repository.NewMedicineRepository(db)
	if _, err := repo.FindAll(); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestFindAll_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "name", "batch", "quantity"}).
		AddRow("not-an-int", "Aspirin", "B001", 10)

	mock.ExpectQuery(`SELECT id, name, batch, quantity FROM medicines`).
		WillReturnRows(rows)

	repo := repository.NewMedicineRepository(db)
	if _, err := repo.FindAll(); err == nil {
		t.Fatal("expected scan error, got nil")
	}
}

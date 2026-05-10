package repository

import (
	"database/sql"

	"github.com/dowglassant/pharmacy-api/internal/model"
)

type MedicineRepository struct {
	db *sql.DB
}

func NewMedicineRepository(db *sql.DB) *MedicineRepository {
	return &MedicineRepository{db: db}
}

func (r *MedicineRepository) Save(m *model.Medicine) error {
	return r.db.QueryRow(
		"INSERT INTO medicines(name, batch, quantity) VALUES($1, $2, $3) RETURNING id",
		m.Name, m.Batch, m.Quantity,
	).Scan(&m.ID)
}

func (r *MedicineRepository) FindAll() ([]model.Medicine, error) {
	rows, err := r.db.Query("SELECT id, name, batch, quantity FROM medicines")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	medicines := make([]model.Medicine, 0)
	for rows.Next() {
		var m model.Medicine
		if err := rows.Scan(&m.ID, &m.Name, &m.Batch, &m.Quantity); err != nil {
			return nil, err
		}
		medicines = append(medicines, m)
	}
	return medicines, rows.Err()
}

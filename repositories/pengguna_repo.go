package repositories

import (
	"database/sql"
	"errors"

	"motocare-api/models"
)

// RepositoriPengguna menangani operasi database untuk tabel pengguna
type RepositoriPengguna struct {
	db *sql.DB
}

// BuatRepositoriPengguna membuat instance baru RepositoriPengguna
func BuatRepositoriPengguna(db *sql.DB) *RepositoriPengguna {
	return &RepositoriPengguna{db: db}
}

// SimpanPengguna menyisipkan baris pengguna baru ke MySQL
func (r *RepositoriPengguna) SimpanPengguna(pengguna *models.Pengguna) error {
	query := `INSERT INTO pengguna (nama, email, kata_sandi, no_hp, peran) VALUES (?, ?, ?, ?, ?)`

	hasil, err := r.db.Exec(query,
		pengguna.Nama,
		pengguna.Email,
		pengguna.KataSandi,
		pengguna.NoHP,
		pengguna.Peran,
	)
	if err != nil {
		return err
	}

	idBaru, err := hasil.LastInsertId()
	if err != nil {
		return err
	}

	pengguna.ID = int(idBaru)
	return nil
}

// CariBerdasarkanEmail mengambil satu data pengguna berdasarkan alamat email
func (r *RepositoriPengguna) CariBerdasarkanEmail(email string) (*models.Pengguna, error) {
	query := `SELECT id, nama, email, kata_sandi, no_hp, peran, dibuat_pada, diperbarui_pada 
	          FROM pengguna WHERE email = ?`

	var p models.Pengguna
	err := r.db.QueryRow(query, email).Scan(
		&p.ID,
		&p.Nama,
		&p.Email,
		&p.KataSandi,
		&p.NoHP,
		&p.Peran,
		&p.DibuatPada,
		&p.DiperbaruiPada,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Kembalikan nil jika email belum terdaftar
		}
		return nil, err
	}

	return &p, nil
}

// CariBerdasarkanID mengambil satu data pengguna berdasarkan ID
func (r *RepositoriPengguna) CariBerdasarkanID(id int) (*models.Pengguna, error) {
	query := `SELECT id, nama, email, kata_sandi, no_hp, peran, dibuat_pada, diperbarui_pada 
	          FROM pengguna WHERE id = ?`

	var p models.Pengguna
	err := r.db.QueryRow(query, id).Scan(
		&p.ID,
		&p.Nama,
		&p.Email,
		&p.KataSandi,
		&p.NoHP,
		&p.Peran,
		&p.DibuatPada,
		&p.DiperbaruiPada,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &p, nil
}

// AmbilSemuaPengguna mengambil daftar seluruh pengguna dengan opsi filter berdasarkan peran
func (r *RepositoriPengguna) AmbilSemuaPengguna(filterPeran string) ([]models.Pengguna, error) {
	daftarPengguna := []models.Pengguna{}

	var (
		rows *sql.Rows
		err  error
	)

	if filterPeran != "" {
		query := `SELECT id, nama, email, no_hp, peran, dibuat_pada, diperbarui_pada 
		          FROM pengguna WHERE peran = ? ORDER BY id ASC`
		rows, err = r.db.Query(query, filterPeran)
	} else {
		query := `SELECT id, nama, email, no_hp, peran, dibuat_pada, diperbarui_pada 
		          FROM pengguna ORDER BY id ASC`
		rows, err = r.db.Query(query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p models.Pengguna
		err := rows.Scan(
			&p.ID,
			&p.Nama,
			&p.Email,
			&p.NoHP,
			&p.Peran,
			&p.DibuatPada,
			&p.DiperbaruiPada,
		)
		if err != nil {
			return nil, err
		}
		daftarPengguna = append(daftarPengguna, p)
	}

	return daftarPengguna, rows.Err()
}
package repositories

import (
	"database/sql"
	"errors"

	"motocare-api/models"
)

// RepositoriPaketServis menangani operasi database untuk tabel paket_servis
type RepositoriPaketServis struct {
	db *sql.DB
}

// BuatRepositoriPaketServis membuat instance baru RepositoriPaketServis
func BuatRepositoriPaketServis(db *sql.DB) *RepositoriPaketServis {
	return &RepositoriPaketServis{db: db}
}

// SimpanPaket menyisipkan paket servis baru ke database
func (r *RepositoriPaketServis) SimpanPaket(paket *models.PaketServis) error {
	query := `INSERT INTO paket_servis (nama_paket, deskripsi, harga_jasa) VALUES (?, ?, ?)`

	hasil, err := r.db.Exec(query, paket.NamaPaket, paket.Deskripsi, paket.HargaJasa)
	if err != nil {
		return err
	}

	idBaru, err := hasil.LastInsertId()
	if err != nil {
		return err
	}

	paket.ID = int(idBaru)
	return nil
}

// AmbilSemuaPaket mengambil seluruh daftar paket servis dari database
func (r *RepositoriPaketServis) AmbilSemuaPaket() ([]models.PaketServis, error) {
	daftarPaket := []models.PaketServis{}

	query := `SELECT id, nama_paket, deskripsi, harga_jasa FROM paket_servis ORDER BY id ASC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p models.PaketServis
		if err := rows.Scan(&p.ID, &p.NamaPaket, &p.Deskripsi, &p.HargaJasa); err != nil {
			return nil, err
		}
		daftarPaket = append(daftarPaket, p)
	}

	return daftarPaket, rows.Err()
}

// CariPaketBerdasarkanID mengambil satu data paket servis berdasarkan ID
func (r *RepositoriPaketServis) CariPaketBerdasarkanID(id int) (*models.PaketServis, error) {
	query := `SELECT id, nama_paket, deskripsi, harga_jasa FROM paket_servis WHERE id = ?`

	var p models.PaketServis
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.NamaPaket, &p.Deskripsi, &p.HargaJasa)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &p, nil
}

// PerbaruiPaket memperbarui data paket servis berdasarkan ID
func (r *RepositoriPaketServis) PerbaruiPaket(paket *models.PaketServis) error {
	query := `UPDATE paket_servis SET nama_paket = ?, deskripsi = ?, harga_jasa = ? WHERE id = ?`
	_, err := r.db.Exec(query, paket.NamaPaket, paket.Deskripsi, paket.HargaJasa, paket.ID)
	return err
}

// HapusPaket menghapus baris paket servis berdasarkan ID
func (r *RepositoriPaketServis) HapusPaket(id int) error {
	query := `DELETE FROM paket_servis WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}
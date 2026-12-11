package repositories

import (
	"database/sql"
	"errors"

	"motocare-api/models"
)

// RepositoriSukuCadang menangani operasi database untuk tabel suku_cadang
type RepositoriSukuCadang struct {
	db *sql.DB
}

// BuatRepositoriSukuCadang membuat instance baru RepositoriSukuCadang
func BuatRepositoriSukuCadang(db *sql.DB) *RepositoriSukuCadang {
	return &RepositoriSukuCadang{db: db}
}

// SimpanSukuCadang menyisipkan item suku cadang baru ke database
func (r *RepositoriSukuCadang) SimpanSukuCadang(barang *models.SukuCadang) error {
	query := `INSERT INTO suku_cadang (kode_barang, nama_barang, stok, harga_satuan) VALUES (?, ?, ?, ?)`

	hasil, err := r.db.Exec(query, barang.KodeBarang, barang.NamaBarang, barang.Stok, barang.HargaSatuan)
	if err != nil {
		return err
	}

	idBaru, err := hasil.LastInsertId()
	if err != nil {
		return err
	}

	barang.ID = int(idBaru)
	return nil
}

// AmbilSemuaSukuCadang mengambil seluruh daftar suku cadang dari database
func (r *RepositoriSukuCadang) AmbilSemuaSukuCadang() ([]models.SukuCadang, error) {
	daftarBarang := []models.SukuCadang{}

	query := `SELECT id, kode_barang, nama_barang, stok, harga_satuan FROM suku_cadang ORDER BY id ASC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var b models.SukuCadang
		if err := rows.Scan(&b.ID, &b.KodeBarang, &b.NamaBarang, &b.Stok, &b.HargaSatuan); err != nil {
			return nil, err
		}
		daftarBarang = append(daftarBarang, b)
	}

	return daftarBarang, rows.Err()
}

// CariSukuCadangBerdasarkanID mengambil satu suku cadang berdasarkan ID
func (r *RepositoriSukuCadang) CariSukuCadangBerdasarkanID(id int) (*models.SukuCadang, error) {
	query := `SELECT id, kode_barang, nama_barang, stok, harga_satuan FROM suku_cadang WHERE id = ?`

	var b models.SukuCadang
	err := r.db.QueryRow(query, id).Scan(&b.ID, &b.KodeBarang, &b.NamaBarang, &b.Stok, &b.HargaSatuan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &b, nil
}

// CariSukuCadangBerdasarkanKode mengambil satu suku cadang berdasarkan kode_barang
func (r *RepositoriSukuCadang) CariSukuCadangBerdasarkanKode(kode string) (*models.SukuCadang, error) {
	query := `SELECT id, kode_barang, nama_barang, stok, harga_satuan FROM suku_cadang WHERE kode_barang = ?`

	var b models.SukuCadang
	err := r.db.QueryRow(query, kode).Scan(&b.ID, &b.KodeBarang, &b.NamaBarang, &b.Stok, &b.HargaSatuan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &b, nil
}

// PerbaruiSukuCadang memperbarui informasi, stok, dan harga suku cadang
func (r *RepositoriSukuCadang) PerbaruiSukuCadang(barang *models.SukuCadang) error {
	query := `UPDATE suku_cadang SET kode_barang = ?, nama_barang = ?, stok = ?, harga_satuan = ? WHERE id = ?`
	_, err := r.db.Exec(query, barang.KodeBarang, barang.NamaBarang, barang.Stok, barang.HargaSatuan, barang.ID)
	return err
}

// HapusSukuCadang menghapus data suku cadang berdasarkan ID
func (r *RepositoriSukuCadang) HapusSukuCadang(id int) error {
	query := `DELETE FROM suku_cadang WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}
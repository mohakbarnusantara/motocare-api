package models

import "time"

// Kendaraan merepresentasikan tabel kendaraan di database
type Kendaraan struct {
	ID         int       `json:"id"`
	IDPengguna int       `json:"id_pengguna"`
	NomorPlat  string    `json:"nomor_plat"`
	Merek      string    `json:"merek"`
	Model      string    `json:"model"`
	Tahun      int       `json:"tahun"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

// RequestKendaraan digunakan untuk payload tambah dan ubah data kendaraan
type RequestKendaraan struct {
	NomorPlat string `json:"nomor_plat"`
	Merek     string `json:"merek"`
	Model     string `json:"model"`
	Tahun     int    `json:"tahun"`
}
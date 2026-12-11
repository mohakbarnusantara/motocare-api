package models

import "time"

// BookingServis merepresentasikan tabel booking_servis di database
type BookingServis struct {
	ID             int       `json:"id"`
	IDPengguna     int       `json:"id_pengguna"`
	IDKendaraan    int       `json:"id_kendaraan"`
	IDPaket        int       `json:"id_paket"`
	IDMekanik      *int      `json:"id_mekanik"` // Pointer (*int) karena bernilai NULL sebelum ditugaskan
	TanggalBooking string    `json:"tanggal_booking"`
	Keluhan        string    `json:"keluhan"`
	Status         string    `json:"status"`
	TotalBiaya     float64   `json:"total_biaya"`
	DibuatPada     time.Time `json:"dibuat_pada"`
}

// DetailSukuCadang merepresentasikan tabel detail_suku_cadang di database
type DetailSukuCadang struct {
	ID           int     `json:"id"`
	IDBooking    int     `json:"id_booking"`
	IDSukuCadang int     `json:"id_suku_cadang"`
	Jumlah       int     `json:"jumlah"`
	Subtotal     float64 `json:"subtotal"`
}

// ItemSukuCadangBooking menampilkan rincian suku cadang beserta info barangnya pada nota
type ItemSukuCadangBooking struct {
	ID           int     `json:"id"`
	IDSukuCadang int     `json:"id_suku_cadang"`
	KodeBarang   string  `json:"kode_barang"`
	NamaBarang   string  `json:"nama_barang"`
	HargaSatuan  float64 `json:"harga_satuan"`
	Jumlah       int     `json:"jumlah"`
	Subtotal     float64 `json:"subtotal"`
}

// ResponsBookingLengkap menampilkan hasil JOIN lengkap antar tabel untuk detail transaksi
type ResponsBookingLengkap struct {
	ID              int                     `json:"id"`
	NamaCustomer    string                  `json:"nama_customer"`
	NomorPlat       string                  `json:"nomor_plat"`
	Kendaraan       string                  `json:"kendaraan"`
	NamaPaket       string                  `json:"nama_paket"`
	HargaJasa       float64                 `json:"harga_jasa"`
	NamaMekanik     *string                 `json:"nama_mekanik"`
	TanggalBooking  string                  `json:"tanggal_booking"`
	Keluhan         string                  `json:"keluhan"`
	Status          string                  `json:"status"`
	DaftarSparepart []ItemSukuCadangBooking `json:"daftar_sparepart"`
	TotalBiaya      float64                 `json:"total_biaya"`
	DibuatPada      time.Time               `json:"dibuat_pada"`
}

// RequestBuatBooking digunakan customer saat membuat jadwal servis baru
type RequestBuatBooking struct {
	IDKendaraan    int    `json:"id_kendaraan"`
	IDPaket        int    `json:"id_paket"`
	TanggalBooking string `json:"tanggal_booking"` // Format: YYYY-MM-DD
	Keluhan        string `json:"keluhan"`
}

// RequestTugaskanMekanik digunakan kasir saat menunjuk mekanik
type RequestTugaskanMekanik struct {
	IDMekanik int `json:"id_mekanik"`
}

// RequestUbahStatus digunakan mekanik saat memperbarui progres pengerjaan
type RequestUbahStatus struct {
	Status string `json:"status"` // "dikerjakan" atau "siap_bayar"
}

// RequestTambahSukuCadang digunakan mekanik saat mencatat suku cadang yang dipasang
type RequestTambahSukuCadang struct {
	IDSukuCadang int `json:"id_suku_cadang"`
	Jumlah       int `json:"jumlah"`
}
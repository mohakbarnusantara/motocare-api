package models

// SukuCadang merepresentasikan tabel suku_cadang di database
type SukuCadang struct {
	ID          int     `json:"id"`
	KodeBarang  string  `json:"kode_barang"`
	NamaBarang  string  `json:"nama_barang"`
	Stok        int     `json:"stok"`
	HargaSatuan float64 `json:"harga_satuan"`
}

// RequestSukuCadang digunakan untuk payload tambah dan ubah suku cadang
type RequestSukuCadang struct {
	KodeBarang  string  `json:"kode_barang"`
	NamaBarang  string  `json:"nama_barang"`
	Stok        int     `json:"stok"`
	HargaSatuan float64 `json:"harga_satuan"`
}
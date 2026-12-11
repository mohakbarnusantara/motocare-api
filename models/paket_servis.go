package models

// PaketServis merepresentasikan tabel paket_servis di database
type PaketServis struct {
	ID        int     `json:"id"`
	NamaPaket string  `json:"nama_paket"`
	Deskripsi string  `json:"deskripsi"`
	HargaJasa float64 `json:"harga_jasa"`
}

// RequestPaketServis digunakan untuk payload tambah dan ubah paket servis
type RequestPaketServis struct {
	NamaPaket string  `json:"nama_paket"`
	Deskripsi string  `json:"deskripsi"`
	HargaJasa float64 `json:"harga_jasa"`
}
package services

import (
	"errors"
	"strings"

	"motocare-api/models"
	"motocare-api/repositories"
)

// ServiceSukuCadang menangani logika bisnis inventaris dan harga suku cadang
type ServiceSukuCadang struct {
	repoSukuCadang *repositories.RepositoriSukuCadang
}

// BuatServiceSukuCadang membuat instance baru ServiceSukuCadang
func BuatServiceSukuCadang(repoSukuCadang *repositories.RepositoriSukuCadang) *ServiceSukuCadang {
	return &ServiceSukuCadang{repoSukuCadang: repoSukuCadang}
}

// TambahSukuCadang memvalidasi dan menyimpan item suku cadang baru
func (s *ServiceSukuCadang) TambahSukuCadang(req models.RequestSukuCadang) (*models.SukuCadang, error) {
	req.KodeBarang = strings.ToUpper(strings.TrimSpace(req.KodeBarang))
	req.NamaBarang = strings.TrimSpace(req.NamaBarang)

	if req.KodeBarang == "" || req.NamaBarang == "" {
		return nil, errors.New("kode barang dan nama barang wajib diisi")
	}
	if req.Stok < 0 {
		return nil, errors.New("stok tidak boleh bernilai negatif")
	}
	if req.HargaSatuan <= 0 {
		return nil, errors.New("harga satuan harus lebih dari 0")
	}

	barangAda, err := s.repoSukuCadang.CariSukuCadangBerdasarkanKode(req.KodeBarang)
	if err != nil {
		return nil, errors.New("gagal memeriksa kode barang")
	}
	if barangAda != nil {
		return nil, errors.New("kode barang sudah terdaftar")
	}

	barangBaru := &models.SukuCadang{
		KodeBarang:  req.KodeBarang,
		NamaBarang:  req.NamaBarang,
		Stok:        req.Stok,
		HargaSatuan: req.HargaSatuan,
	}

	if err := s.repoSukuCadang.SimpanSukuCadang(barangBaru); err != nil {
		return nil, errors.New("gagal menyimpan data suku cadang")
	}

	return barangBaru, nil
}

// AmbilSemuaSukuCadang mengembalikan daftar seluruh suku cadang
func (s *ServiceSukuCadang) AmbilSemuaSukuCadang() ([]models.SukuCadang, error) {
	daftar, err := s.repoSukuCadang.AmbilSemuaSukuCadang()
	if err != nil {
		return nil, errors.New("gagal mengambil daftar suku cadang")
	}
	return daftar, nil
}

// AmbilDetailSukuCadang mengambil detail satu suku cadang berdasarkan ID
func (s *ServiceSukuCadang) AmbilDetailSukuCadang(id int) (*models.SukuCadang, error) {
	barang, err := s.repoSukuCadang.CariSukuCadangBerdasarkanID(id)
	if err != nil {
		return nil, errors.New("gagal mengambil detail suku cadang")
	}
	if barang == nil {
		return nil, errors.New("suku cadang tidak ditemukan")
	}
	return barang, nil
}

// PerbaruiSukuCadang memvalidasi dan memperbarui data suku cadang
func (s *ServiceSukuCadang) PerbaruiSukuCadang(id int, req models.RequestSukuCadang) (*models.SukuCadang, error) {
	barangAda, err := s.repoSukuCadang.CariSukuCadangBerdasarkanID(id)
	if err != nil {
		return nil, errors.New("gagal memeriksa data suku cadang")
	}
	if barangAda == nil {
		return nil, errors.New("suku cadang tidak ditemukan")
	}

	req.KodeBarang = strings.ToUpper(strings.TrimSpace(req.KodeBarang))
	req.NamaBarang = strings.TrimSpace(req.NamaBarang)

	if req.KodeBarang == "" || req.NamaBarang == "" {
		return nil, errors.New("kode barang dan nama barang wajib diisi")
	}
	if req.Stok < 0 {
		return nil, errors.New("stok tidak boleh bernilai negatif")
	}
	if req.HargaSatuan <= 0 {
		return nil, errors.New("harga satuan harus lebih dari 0")
	}

	// Pastikan kode baru tidak bentrok dengan suku cadang lain
	barangKodeSama, err := s.repoSukuCadang.CariSukuCadangBerdasarkanKode(req.KodeBarang)
	if err != nil {
		return nil, errors.New("gagal memeriksa duplikasi kode barang")
	}
	if barangKodeSama != nil && barangKodeSama.ID != id {
		return nil, errors.New("kode barang sudah digunakan oleh item lain")
	}

	barangAda.KodeBarang = req.KodeBarang
	barangAda.NamaBarang = req.NamaBarang
	barangAda.Stok = req.Stok
	barangAda.HargaSatuan = req.HargaSatuan

	if err := s.repoSukuCadang.PerbaruiSukuCadang(barangAda); err != nil {
		return nil, errors.New("gagal memperbarui data suku cadang")
	}

	return barangAda, nil
}

// HapusSukuCadang menghapus item suku cadang berdasarkan ID
func (s *ServiceSukuCadang) HapusSukuCadang(id int) error {
	barangAda, err := s.repoSukuCadang.CariSukuCadangBerdasarkanID(id)
	if err != nil {
		return errors.New("gagal memeriksa data suku cadang")
	}
	if barangAda == nil {
		return errors.New("suku cadang tidak ditemukan")
	}

	if err := s.repoSukuCadang.HapusSukuCadang(id); err != nil {
		return errors.New("suku cadang tidak dapat dihapus karena sudah tercatat pada riwayat servis")
	}

	return nil
}